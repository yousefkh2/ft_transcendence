<template>
	<aside
		class="flex flex-col gap-2.5 min-h-0 p-4 overflow-y-auto text-on-surface bg-surface-raised border-l border-border"
		:aria-label="t('play.transcript.title')"
	>
		<h2 class="text-md font-extrabold">{{ t('play.transcript.title') }}</h2>
		<p v-if="statusText" class="text-sm text-on-surface-variant" role="status">{{ statusText }}</p>

		<!-- role="log": screen readers announce new lines as they arrive. -->
		<ol ref="list" class="flex flex-col gap-2 max-h-[50vh] overflow-y-auto" role="log">
			<li
				v-for="line in lines"
				:key="line.id"
				class="flex flex-col gap-0.5 max-w-[90%] px-3 py-2 rounded-md border border-border-subtle"
				:class="line.fromSelf ? 'self-end bg-primary-container' : 'bg-surface'"
			>
				<span class="text-xs font-bold text-on-surface-variant">{{ line.fromSelf ? t('play.transcript.you') : t('play.transcript.partner') }}</span>
				<span class="text-sm">{{ line.text }}</span>
			</li>
			<li
				v-if="partial"
				class="flex flex-col gap-0.5 max-w-[90%] px-3 py-2 rounded-md border border-border-subtle self-end bg-primary-container opacity-70"
				aria-hidden="true"
			>
				<span class="text-xs font-bold text-on-surface-variant">{{ t('play.transcript.you') }}</span>
				<span class="text-sm">{{ partial }}…</span>
			</li>
		</ol>
		<p v-if="status === 'live' && lines.length === 0 && !partial" class="text-sm text-on-surface-variant">{{ t('play.transcript.empty') }}</p>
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
