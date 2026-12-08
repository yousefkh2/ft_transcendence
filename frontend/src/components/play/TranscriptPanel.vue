<template>
	<aside class="transcript" :aria-label="t('play.transcript.title')">
		<h2 class="title">{{ t('play.transcript.title') }}</h2>
		<p v-if="statusText" class="status" role="status">{{ statusText }}</p>

		<!-- role="log": screen readers announce new lines as they arrive. -->
		<ol ref="list" class="lines" role="log">
			<li v-for="line in lines" :key="line.id" class="line" :class="{ self: line.fromSelf }">
				<span class="speaker">{{ line.fromSelf ? t('play.transcript.you') : t('play.transcript.partner') }}</span>
				<span class="text">{{ line.text }}</span>
			</li>
			<li v-if="partial" class="line self partial" aria-hidden="true">
				<span class="speaker">{{ t('play.transcript.you') }}</span>
				<span class="text">{{ partial }}…</span>
			</li>
		</ol>
		<p v-if="status === 'live' && lines.length === 0 && !partial" class="hint">{{ t('play.transcript.empty') }}</p>

	</aside>
</template>

<script setup lang="ts">
import { computed, nextTick, ref, watch } from 'vue';
import { t } from '../../i18n';
import type { TranscriptLine, TranscriptStatus } from '../../composables/useLiveTranscript';

const props = defineProps<{
	status: TranscriptStatus;
	lines: TranscriptLine[];
	partial: string;
}>();

const list = ref<HTMLOListElement | null>(null);

const statusText = computed(() => {
	switch (props.status) {
		case 'idle':
			return t('play.transcript.idle');
		case 'connecting':
			return t('play.transcript.connecting');
		case 'unavailable':
			return t('play.transcript.unavailable');
		default:
			return '';
	}
});

// Keep the newest line in view.
watch(
	() => [props.lines.length, props.partial],
	async () => {
		await nextTick();
		list.value?.scrollTo({ top: list.value.scrollHeight });
	},
);
</script>

<style scoped>
	.transcript {
		display: flex;
		flex-direction: column;
		gap: 10px;
		min-height: 0;
		padding: 16px;
		overflow-y: auto;
		color: var(--color-on-surface);
		background: var(--color-surface-raised);
		border-left: 1px solid var(--color-border);
	}

	.title {
		margin: 0;
		font-size: var(--text-md);
		font-weight: 800;
	}

	.status,
	.hint {
		margin: 0;
		font-size: var(--text-sm);
		color: var(--color-on-surface-variant);
	}

	.hint.error {
		color: var(--color-error);
	}

	.lines {
		display: flex;
		flex-direction: column;
		gap: 8px;
		margin: 0;
		padding: 0;
		list-style: none;
		max-height: 50vh;
		overflow-y: auto;
	}

	.line {
		display: flex;
		flex-direction: column;
		gap: 2px;
		max-width: 90%;
		padding: 8px 12px;
		border-radius: var(--radius-md);
		background: var(--color-surface);
		border: 1px solid var(--color-border-subtle);
	}

	.line.self {
		align-self: flex-end;
		background: var(--color-primary-container);
	}

	.line.partial {
		opacity: 0.7;
	}

	.speaker {
		font-size: var(--text-xs);
		font-weight: 700;
		color: var(--color-on-surface-variant);
	}

	.text {
		font-size: var(--text-sm);
	}
</style>
