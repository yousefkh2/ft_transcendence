<template>
	<section
		class="absolute inset-0 z-2 m-auto flex h-fit max-h-[calc(100%-32px)] w-[min(480px,calc(100%-32px))] flex-col gap-3 overflow-y-auto p-6 text-on-surface bg-surface-raised border border-border rounded-lg shadow-lg animate-modal-in motion-reduce:animate-none"
		role="dialog"
		aria-labelledby="debrief-title"
		@keydown.esc="emit('close')"
	>
		<p class="text-xs font-bold uppercase tracking-[0.08em] text-on-surface-variant">{{ t('play.transcript.review.roundOver') }}</p>
		<h2 id="debrief-title" ref="heading" class="text-lg font-extrabold outline-none" tabindex="-1">{{ t('play.transcript.review.title') }}</h2>

		<div aria-live="polite">
			<ul v-if="corrections.length > 0" class="flex flex-col gap-2.5">
				<li
					v-for="(correction, index) in corrections"
					:key="index"
					class="flex flex-col gap-1 px-3.5 py-3 rounded-md bg-surface border border-border-subtle"
				>
					<p class="text-sm text-error line-through"><span class="sr-only">{{ t('play.transcript.review.said') }}</span>{{ correction.said }}</p>
					<p class="text-md font-bold text-on-success-container"><span class="sr-only">{{ t('play.transcript.review.better') }}</span>{{ correction.better }}</p>
					<p v-if="correction.why" class="text-sm text-on-surface-variant">{{ correction.why }}</p>
				</li>
			</ul>
			<p v-if="reviewStatus === 'loading'" class="text-sm text-on-surface-variant">{{ t('play.transcript.review.loading') }}</p>
			<p v-else-if="reviewStatus === 'none'" class="text-sm text-on-surface-variant">{{ t('play.transcript.review.none') }}</p>
			<p v-else-if="reviewStatus === 'error'" class="text-sm text-error">{{ t('play.transcript.review.error') }}</p>
		</div>

		<BaseButton class="self-end" variant="primary" pill @click="emit('close')">{{ t('play.transcript.review.close') }}</BaseButton>
	</section>
</template>

<script setup lang="ts">
import { onMounted, ref } from 'vue';
import { t } from '../../i18n';
import BaseButton from '../base/BaseButton.vue';
import type { Correction, ReviewStatus } from '../../composables/useLiveTranscript';

defineProps<{
	reviewStatus: ReviewStatus;
	corrections: Correction[];
}>();

const emit = defineEmits<{ close: [] }>();

const heading = ref<HTMLHeadingElement | null>(null);

// Keyboard and screen reader users land on the card when it opens.
onMounted(() => heading.value?.focus());
</script>
