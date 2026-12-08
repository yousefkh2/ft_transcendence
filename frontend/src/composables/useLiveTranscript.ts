import { onBeforeUnmount, ref, watch } from 'vue';
import { apiUrl, request } from '../api/client';
import { getToken } from '../auth/session';
import type { SignalMessage, useVoiceChat } from './useVoiceChat';

// Live transcript of a round (each player streams their own mic to Soniox) and the AI corrections
// after it.

export interface TranscriptLine {
	id: number;
	fromSelf: boolean;
	text: string;
}

export interface Correction {
	said: string;
	better: string;
	why: string;
}

// 'disabled': no API keys on the server, the game runs without the panel.
export type TranscriptStatus = 'idle' | 'connecting' | 'live' | 'unavailable' | 'disabled' | 'finished';
export type ReviewStatus = 'idle' | 'loading' | 'done' | 'none' | 'error';

const SONIOX_WEBSOCKET = 'wss://stt-rt.soniox.com/transcribe-websocket';
const AUDIO_CHUNK_MS = 120;
// Coughs and noise still come back as words, with low confidence: such sentences are dropped.
const MIN_AVERAGE_CONFIDENCE = 0.5;

// "<end>" marks the end of a sentence.
interface SonioxToken {
	text: string;
	is_final: boolean;
	confidence?: number;
}

interface SonioxMessage {
	tokens?: SonioxToken[];
	error_code?: number;
}

function recorderMimeType(): string | undefined {
	return ['audio/webm;codecs=opus', 'audio/ogg;codecs=opus'].find((type) => MediaRecorder.isTypeSupported(type));
}

type VoiceChat = ReturnType<typeof useVoiceChat>;

export function useLiveTranscript(voice: VoiceChat) {
	const status = ref<TranscriptStatus>('idle');
	const lines = ref<TranscriptLine[]>([]);
	const partial = ref(''); // our own unfinished sentence
	const reviewStatus = ref<ReviewStatus>('idle');
	const corrections = ref<Correction[]>([]);

	let socket: WebSocket | null = null;
	let recorder: MediaRecorder | null = null;
	let nextLineId = 0;
	let round = 0; // async answers from an older round are ignored
	let transcribed = false;
	let sentence = '';
	let confidences: number[] = [];

	async function start(code: string) {
		stop();
		const thisRound = ++round;
		lines.value = [];
		partial.value = '';
		corrections.value = [];
		reviewStatus.value = 'idle';
		transcribed = false;
		status.value = 'connecting';

		const track = voice.microphoneTrack();
		if (!track) {
			status.value = 'unavailable';
			return;
		}
		try {
			const session = await request<{ enabled: boolean; apiKey?: string; config?: object }>(
				`/api/lobbies/${encodeURIComponent(code)}/transcription-session`,
				{ method: 'POST' },
			);
			if (thisRound !== round) return;
			if (!session.enabled || !session.apiKey) {
				status.value = 'disabled';
				return;
			}

			// The temporary key goes in the protocol list: browsers cannot set headers on a WebSocket.
			const ws = new WebSocket(SONIOX_WEBSOCKET, ['soniox-api-key', session.apiKey]);
			socket = ws;
			ws.onopen = () => {
				if (socket !== ws) return;
				ws.send(JSON.stringify(session.config));
				const media = new MediaRecorder(new MediaStream([track]), { mimeType: recorderMimeType() });
				recorder = media;
				media.ondataavailable = (event) => {
					if (socket === ws && ws.readyState === WebSocket.OPEN && event.data.size > 0) ws.send(event.data);
				};
				media.start(AUDIO_CHUNK_MS);
				status.value = 'live';
				transcribed = true;
			};
			ws.onmessage = (event) => {
				if (socket === ws) handleSonioxMessage(event.data);
			};
			ws.onclose = () => {
				if (socket !== ws) return;
				stop();
				status.value = 'unavailable';
			};
		} catch {
			if (thisRound === round) {
				stop();
				status.value = 'unavailable';
			}
		}
	}

	function handleSonioxMessage(data: unknown) {
		if (typeof data !== 'string') return;
		let message: SonioxMessage;
		try {
			message = JSON.parse(data);
		} catch {
			return;
		}
		if (message.error_code) {
			stop();
			status.value = 'unavailable';
			return;
		}
		// Final words never change; the others are a guess that Soniox may still revise.
		let pending = '';
		for (const token of message.tokens ?? []) {
			if (!token.is_final) {
				pending += token.text;
			} else if (token.text === '<end>') {
				finishSentence();
			} else {
				sentence += token.text;
				confidences.push(token.confidence ?? 1);
			}
		}
		partial.value = (sentence + pending).trim();
	}

	function finishSentence() {
		const text = sentence.trim();
		const average = confidences.reduce((sum, value) => sum + value, 0) / (confidences.length || 1);
		sentence = '';
		confidences = [];
		if (text && average >= MIN_AVERAGE_CONFIDENCE) voice.sendTranscript(text);
	}

	function stop() {
		const ws = socket;
		socket = null;
		if (recorder && recorder.state !== 'inactive') recorder.stop();
		recorder = null;
		ws?.close();
		sentence = '';
		confidences = [];
		partial.value = '';
	}

	async function loadReview(code: string) {
		const thisRound = round;
		reviewStatus.value = 'loading';
		corrections.value = [];
		try {
			// fetch, not request(): the answer is streamed.
			const response = await fetch(`${apiUrl}/api/lobbies/${encodeURIComponent(code)}/review`, {
				method: 'POST',
				headers: { Authorization: `Bearer ${getToken()}` },
			});
			if (!response.ok || !response.body) throw new Error(`review failed (${response.status})`);

			const reader = response.body.getReader();
			const decoder = new TextDecoder();
			let buffer = '';
			let sawNone = false;
			for (;;) {
				const { done, value } = await reader.read();
				if (thisRound !== round) return;
				buffer += decoder.decode(value, { stream: !done });
				const complete = buffer.split('\n');
				buffer = done ? '' : (complete.pop() ?? '');
				for (const line of complete) sawNone = addCorrectionLine(line) || sawNone;
				if (done) break;
			}
			reviewStatus.value = corrections.value.length > 0 ? 'done' : sawNone ? 'none' : 'error';
		} catch {
			if (thisRound === round) reviewStatus.value = 'error';
		}
	}

	// Returns true for the line "NONE" (nothing to correct).
	function addCorrectionLine(line: string): boolean {
		if (line.trim() === 'NONE') return true;
		// The stream is the raw model answer, which sometimes starts lines with "1." or "-".
		const parts = line
			.replace(/^\s*(\d+[.)]|[-*•])\s+/, '')
			.split('|||')
			.map((part) => part.trim());
		if (parts.length === 3 && parts[0] && parts[1] && corrections.value.length < 3) {
			corrections.value.push({ said: parts[0], better: parts[1], why: parts[2] });
		}
		return false;
	}

	const stopListening = voice.onRoundEvent((message: SignalMessage) => {
		const code = voice.currentRoom();
		switch (message.type) {
			case 'round.started':
				if (code) start(code);
				break;
			case 'voice.transcript':
				if (message.text) {
					lines.value.push({ id: nextLineId++, fromSelf: message.fromUser === voice.selfId.value, text: message.text });
				}
				break;
			case 'round.finished':
				stop();
				if (status.value === 'disabled') break;
				status.value = 'finished';
				if (code && transcribed) loadReview(code);
				break;
		}
	});

	// Left the lobby during a round: stop sending the mic to Soniox.
	watch(voice.status, (voiceStatus) => {
		if (voiceStatus === 'off' && (status.value === 'connecting' || status.value === 'live')) {
			round++;
			stop();
			status.value = 'idle';
		}
	});

	onBeforeUnmount(() => {
		stopListening();
		round++;
		stop();
	});

	return { status, lines, partial, reviewStatus, corrections };
}
