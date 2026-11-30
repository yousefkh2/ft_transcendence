<template>
	<section id="gamification" class="max-w-[1200px] mx-auto px-10 py-16 max-[900px]:px-4 max-[900px]:py-12">
		<div class="max-w-[620px] mt-0 mx-auto mb-12 text-center">
			<BaseEyebrow>{{ t('landing.gamification.eyebrow') }}</BaseEyebrow>
			<h2 class="text-[clamp(28px,4vw,40px)] font-extrabold tracking-[-0.02em] leading-[1.15] mt-3 mb-0 mx-0">{{ t('landing.gamification.title') }}</h2>
		</div>

		<div class="grid grid-cols-[repeat(auto-fit,minmax(280px,1fr))] gap-5">
			<BaseCard size="lg">
				<h3 class="text-[18px] font-bold mt-0 mx-0 mb-2">{{ t('landing.gamification.xpTitle') }}</h3>
				<p class="text-[14.5px] leading-[1.5] text-on-surface-variant mt-0 mx-0 mb-5">{{ t('landing.gamification.xpText') }}</p>
				<div class="flex flex-col gap-2">
					<div class="flex items-baseline justify-between font-mono">
						<span class="font-bold text-md text-on-surface">{{ t('landing.gamification.level', { level: 7 }) }}</span>
						<span class="text-xs text-on-surface-variant">{{ formatNumber(2140) }} / {{ t('common.xp', { xp: formatNumber(3000) }) }}</span>
					</div>
					<div class="w-full h-2.5 rounded-pill bg-border overflow-hidden">
						<div class="h-full rounded-pill bg-[linear-gradient(90deg,var(--color-primary-container),var(--color-primary))]" style="width: 71%"></div>
					</div>
				</div>
			</BaseCard>

			<BaseCard size="lg">
				<h3 class="text-[18px] font-bold mt-0 mx-0 mb-2">{{ t('landing.gamification.flashcardsTitle') }}</h3>
				<p class="text-[14.5px] leading-[1.5] text-on-surface-variant mt-0 mx-0 mb-5">{{ t('landing.gamification.flashcardsText') }}</p>
				<div class="flex flex-col gap-1.5 p-4 rounded-md bg-surface border border-border-strong">
					<span class="text-md text-on-surface-variant line-through decoration-error">Ich habe gegeht nach Hause.</span>
					<span class="text-[15px] font-bold text-on-surface">Ich bin nach Hause gegangen.</span>
					<p class="text-sm leading-[1.5] text-on-surface-variant mt-1 mx-0 mb-0">{{ t('landing.gamification.flashcardExplanation') }}</p>
				</div>
			</BaseCard>

			<BaseCard size="lg">
				<h3 class="text-[18px] font-bold mt-0 mx-0 mb-2">{{ t('landing.gamification.friendsTitle') }}</h3>
				<p class="text-[14.5px] leading-[1.5] text-on-surface-variant mt-0 mx-0 mb-5">{{ t('landing.gamification.friendsText') }}</p>
				<ul class="list-none flex flex-col gap-1 m-0 p-0">
					<li v-for="(friend, index) in friends" :key="friend.xp" class="flex items-center gap-3 px-3 py-2.5 rounded-sm odd:bg-surface">
						<span class="font-mono font-bold text-sm text-primary-container w-4">{{ index + 1 }}</span>
						<span class="flex-1 font-semibold text-md text-on-surface">{{ friend.name ?? t('landing.gamification.you') }}</span>
						<span class="font-mono text-[12.5px] text-on-surface-variant">{{ t('common.xp', { xp: formatNumber(friend.xp) }) }}</span>
					</li>
				</ul>
			</BaseCard>
		</div>
	</section>
</template>

<script setup lang="ts">
import BaseEyebrow from '../base/BaseEyebrow.vue';
import BaseCard from '../base/BaseCard.vue';
import { t } from '../../i18n';
import { formatNumber } from '../../utils/format';
const friends = [
	{ name: 'jonas.k', xp: 5820 },
	{ name: 'mei_learns', xp: 4390 },
	// The demo player shown as "you" in the current language.
	{ name: undefined, xp: 2140 },
];
</script>
