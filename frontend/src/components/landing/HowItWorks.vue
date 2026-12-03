<template>
	<section id="how-it-works" class="max-w-[1200px] mx-auto px-10 py-16 max-[900px]:px-4 max-[900px]:py-12">
		<div class="max-w-[620px] mt-0 mx-auto mb-12 text-center">
			<BaseEyebrow>{{ t('landing.steps.eyebrow') }}</BaseEyebrow>
			<h2 class="text-[clamp(28px,4vw,40px)] font-extrabold tracking-[-0.02em] leading-[1.15] mt-3 mb-0 mx-0">{{ t('landing.steps.title') }}</h2>
		</div>

		<div class="grid grid-cols-[repeat(auto-fit,minmax(230px,1fr))] gap-5">
			<BaseCard v-for="step in steps" :key="step.number" size="lg">
				<span class="block font-mono font-extrabold text-[20px] text-primary-container mb-3">{{ step.number }}</span>
				<h3 class="text-[18px] font-bold mt-0 mx-0 mb-2">{{ t(step.title) }}</h3>
				<p class="text-[14.5px] leading-[1.5] text-on-surface-variant m-0">{{ t(step.description) }}</p>
			</BaseCard>
		</div>
	</section>
</template>

<script setup lang="ts">
import BaseEyebrow from '../base/BaseEyebrow.vue';
import BaseCard from '../base/BaseCard.vue';
import { t } from '../../i18n';
const steps = [
	{ number: '01', title: 'landing.steps.matchedTitle', description: 'landing.steps.matchedText' },
	{ number: '02', title: 'landing.steps.roleTitle', description: 'landing.steps.roleText' },
	{ number: '03', title: 'landing.steps.speakTitle', description: 'landing.steps.speakText' },
	{ number: '04', title: 'landing.steps.reviewTitle', description: 'landing.steps.reviewText' },
] as const;
</script>
