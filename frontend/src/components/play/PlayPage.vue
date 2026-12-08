<template>
	<div class="flex flex-col h-dvh bg-surface-inverse font-display">
		<header class="flex items-center justify-between gap-4 px-8 py-3 bg-surface border-b border-border max-[640px]:px-4 max-[640px]:py-2.5">
			<RouterLink to="/dashboard" class="flex items-center gap-2.5 text-on-surface no-underline" aria-label="LingoDash">
				<img :src="logo" alt="" class="w-[34px] h-[34px] object-contain" />
				<span class="font-extrabold text-lg max-[640px]:hidden">LingoDash</span>
			</RouterLink>
			<!-- Small phones: icon-only buttons; the text stays for screen readers. -->
			<div class="flex gap-2.5 max-[480px]:gap-1.5">
				<span
					v-if="voice.status.value !== 'off'"
					class="inline-flex items-center gap-1.5 px-3 py-1.5 rounded-pill text-sm font-bold border"
					:class="VOICE_STATUS_CLASSES[voice.status.value] ?? 'text-on-surface bg-surface border-border'"
					role="status"
				>
					<BaseIcon :name="voice.status.value === 'mic-denied' || voice.muted.value ? 'mic-off' : 'mic'" :size="16" />
					<span class="max-[480px]:sr-only">{{ t(VOICE_STATUS_KEYS[voice.status.value]) }}</span>
				</span>
				<BaseButton
					v-if="voice.status.value === 'connected' || voice.status.value === 'waiting'"
					variant="ghost"
					pill
					class="max-[480px]:px-3"
					:aria-pressed="voice.muted.value"
					@click="voice.toggleMute"
				>
					<BaseIcon :name="voice.muted.value ? 'mic-off' : 'mic'" :size="16" />
					<span class="max-[480px]:sr-only">{{ voice.muted.value ? t('play.voice.unmute') : t('play.voice.mute') }}</span>
				</BaseButton>
				<BaseButton variant="ghost" pill class="max-[480px]:px-3" @click="enterFullscreen"><BaseIcon name="maximize" :size="16" /><span class="max-[480px]:sr-only">{{ t('play.fullscreen') }}</span></BaseButton>
				<BaseButton to="/dashboard" variant="outline" pill class="max-[480px]:px-3"><BaseIcon name="arrow-left" :size="16" /><span class="max-[480px]:sr-only">{{ t('play.back') }}</span></BaseButton>
			</div>
		</header>

		<!-- The game is designed for 16:9. The frame keeps that shape and is as large as fits, so Godot
		     never adds black bars; leftover space shows the page background instead.
		     During a round the transcript gets its own column (below the game on narrow screens). -->
		<main
			id="main"
			class="relative flex-1 min-h-0 grid bg-surface"
			:class="showTranscript ? 'grid-cols-[minmax(0,1fr)_320px] max-[900px]:grid-cols-1 max-[900px]:grid-rows-[minmax(0,1fr)_minmax(0,40%)]' : 'grid-cols-1'"
			tabindex="-1"
		>
			<h1 class="sr-only">{{ t('play.heading') }}</h1>
			<div class="relative min-w-0 min-h-0 grid place-items-center [container-type:size]">
				<iframe
					ref="gameFrame"
					class="block w-[min(100cqw,100cqh*16/9)] aspect-video border-0 bg-[#000] fullscreen:w-full fullscreen:h-full"
					src="/game.html"
					:title="t('play.gameTitle')"
					allow="fullscreen; microphone"
					@load="loaded = true"
				></iframe>
				<div v-if="!loaded" class="absolute inset-0 flex flex-col items-center justify-center gap-3.5 text-on-primary text-md font-semibold bg-surface-inverse" role="status">
					<BrandBolt />
					<span>{{ t('play.loading') }}</span>
				</div>
				<RoundDebrief
					v-if="debriefOpen"
					:review-status="transcript.reviewStatus.value"
					:corrections="transcript.corrections.value"
					@close="debriefOpen = false"
				/>
			</div>
			<TranscriptPanel
				v-if="showTranscript"
				:status="transcript.status.value"
				:lines="transcript.lines.value"
				:partial="transcript.partial.value"
			/>
		</main>
	</div>
</template>

<script setup lang="ts">
import { computed, onBeforeUnmount, onMounted, ref, watch } from 'vue';
import logo from '../../images/logo-transparent.png';
import { useHeartbeat } from '../../composables/useHeartbeat';
import { useVoiceChat, type VoiceStatus } from '../../composables/useVoiceChat';
import { getToken, hasValidSession } from '../../auth/session';
import BaseButton from '../base/BaseButton.vue';
import BaseIcon from '../base/BaseIcon.vue';
import { t } from '../../i18n';
import BrandBolt from '../base/BrandBolt.vue';
import TranscriptPanel from './TranscriptPanel.vue';
import RoundDebrief from './RoundDebrief.vue';
import { useLiveTranscript } from '../../composables/useLiveTranscript';

useHeartbeat();

const gameFrame = ref<HTMLIFrameElement | null>(null);
const loaded = ref(false);
const voice = useVoiceChat();
const transcript = useLiveTranscript(voice);

const debriefOpen = ref(false);
watch(transcript.reviewStatus, (status) => {
	if (status === 'loading') debriefOpen.value = true;
	if (status === 'idle') debriefOpen.value = false;
});
// Stays after the round: the game leaves the voice chat while the corrections are still arriving.
const showTranscript = computed(
	() => transcript.status.value !== 'disabled' && (voice.status.value !== 'off' || transcript.status.value === 'finished'),
);

const VOICE_STATUS_KEYS = {
	off: 'play.voice.off',
	'requesting-mic': 'play.voice.requestingMic',
	'mic-denied': 'play.voice.micDenied',
	waiting: 'play.voice.waiting',
	connected: 'play.voice.connected',
	error: 'play.voice.error',
} as const satisfies Record<VoiceStatus, string>;

const VOICE_STATUS_CLASSES: Partial<Record<VoiceStatus, string>> = {
	connected: 'text-on-primary bg-success border-transparent',
	'mic-denied': 'text-on-primary bg-tertiary border-transparent',
	error: 'text-on-primary bg-tertiary border-transparent',
};

// Messages to the game go only to our own origin.
function postToGame(message: Record<string, unknown>) {
	gameFrame.value?.contentWindow?.postMessage(JSON.stringify(message), window.location.origin);
}

// The game shows the voice state in its lobby; the backend blocks "ready" until it is 'connected'.
function sendVoiceStatus() {
	postToGame({ type: 'lingodash:voice-status', status: voice.status.value, muted: voice.muted.value });
}
watch([voice.status, voice.muted], sendVoiceStatus);

// The Godot game asks for the login token once it has started. Only our own iframe, on our own
// origin, gets an answer, and the reply is addressed to that origin only. The game gets the signed
// session token (never the password) and the backend checks it on every request.
function onGameMessage(event: MessageEvent) {
	const frameWindow = gameFrame.value?.contentWindow;
	if (!frameWindow || event.source !== frameWindow || event.origin !== window.location.origin) return;
	if (typeof event.data !== 'string') return;

	let message: { type?: unknown; roomCode?: unknown };
	try {
		message = JSON.parse(event.data);
	} catch {
		return;
	}

	switch (message?.type) {
		case 'lingodash:auth-request':
			postToGame({ type: 'lingodash:auth', token: hasValidSession() ? getToken() : null });
			break;
		// Sent by the game when it enters a lobby, and when it goes back to the lobby list.
		case 'lingodash:voice-join':
			if (typeof message.roomCode === 'string') voice.join(message.roomCode);
			sendVoiceStatus();
			break;
		case 'lingodash:voice-leave':
			voice.leave();
			break;
	}
}

onMounted(() => window.addEventListener('message', onGameMessage));
onBeforeUnmount(() => window.removeEventListener('message', onGameMessage));

function enterFullscreen() {
	gameFrame.value?.requestFullscreen();
}
</script>
