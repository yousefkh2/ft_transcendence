<template>
	<section
		class="debrief"
		role="dialog"
		aria-labelledby="debrief-title"
		@keydown.esc="emit('close')"
	>
		<p class="kicker">{{ t('play.transcript.review.roundOver') }}</p>
		<h2 id="debrief-title" ref="heading" class="title" tabindex="-1">{{ t('play.transcript.review.title') }}</h2>

		<div aria-live="polite">
			<ul v-if="corrections.length > 0" class="corrections">
				<li v-for="(correction, index) in corrections" :key="index" class="correction">
					<p class="said"><span class="sr-only">{{ t('play.transcript.review.said') }}</span>{{ correction.said }}</p>
					<p class="better"><span class="sr-only">{{ t('play.transcript.review.better') }}</span>{{ correction.better }}</p>
					<p v-if="correction.why" class="why">{{ correction.why }}</p>
				</li>
			</ul>
			<p v-if="reviewStatus === 'loading'" class="hint">{{ t('play.transcript.review.loading') }}</p>
			<p v-else-if="reviewStatus === 'none'" class="hint">{{ t('play.transcript.review.none') }}</p>
			<p v-else-if="reviewStatus === 'error'" class="hint error">{{ t('play.transcript.review.error') }}</p>
		</div>

		<BaseButton class="close" variant="primary" pill @click="emit('close')">{{ t('play.transcript.review.close') }}</BaseButton>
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

<style scoped>
	.debrief {
		position: absolute;
		inset: 0;
		margin: auto;
		height: fit-content;
		z-index: 2;
		display: flex;
		flex-direction: column;
		gap: 12px;
		width: min(480px, calc(100% - 32px));
		max-height: calc(100% - 32px);
		padding: 24px;
		overflow-y: auto;
		color: var(--color-on-surface);
		background: var(--color-surface-raised);
		border: 1px solid var(--color-border);
		border-radius: var(--radius-lg, 16px);
		box-shadow: 0 24px 60px rgb(0 0 0 / 0.45);
		animation: pop-in 0.25s ease-out;
	}

	@keyframes pop-in {
		from {
			opacity: 0;
			transform: scale(0.95);
		}
	}

	@media (prefers-reduced-motion: reduce) {
		.debrief {
			animation: none;
		}
	}

	.kicker {
		margin: 0;
		font-size: var(--text-xs);
		font-weight: 700;
		letter-spacing: 0.08em;
		text-transform: uppercase;
		color: var(--color-on-surface-variant);
	}

	.title {
		margin: 0;
		font-size: var(--text-lg, 1.25rem);
		font-weight: 800;
		outline: none;
	}

	.hint {
		margin: 0;
		font-size: var(--text-sm);
		color: var(--color-on-surface-variant);
	}

	.hint.error {
		color: var(--color-error);
	}

	.corrections {
		display: flex;
		flex-direction: column;
		gap: 10px;
		margin: 0;
		padding: 0;
		list-style: none;
	}

	.correction {
		display: flex;
		flex-direction: column;
		gap: 4px;
		padding: 12px 14px;
		border-radius: var(--radius-md);
		background: var(--color-surface);
		border: 1px solid var(--color-border-subtle);
	}

	.correction p {
		margin: 0;
		font-size: var(--text-sm);
	}

	.said {
		text-decoration: line-through;
		color: var(--color-error);
	}

	.better {
		font-size: var(--text-md);
		font-weight: 700;
		color: var(--color-on-success-container);
	}

	.why {
		color: var(--color-on-surface-variant);
	}

	.close {
		align-self: flex-end;
	}
</style>
