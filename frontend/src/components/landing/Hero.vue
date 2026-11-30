<template>
	<section class="grid grid-cols-2 items-center gap-12 max-w-[1200px] mx-auto px-10 py-24 max-[900px]:grid-cols-1 max-[900px]:text-center max-[900px]:px-4 max-[900px]:py-12">
		<div>
			<h1 class="max-w-[780px] m-0 text-[clamp(42px,9vw,84px)] leading-[0.95] tracking-[0]">
				{{ t('landing.hero.headline') }}
				<span class="text-primary">{{ t('landing.hero.headlineAccent') }}</span>
			</h1>
			<p class="max-w-[480px] text-on-surface-variant text-[16px] leading-[1.6] my-8 mx-0 max-[900px]:mx-auto">
				{{ t('landing.hero.text') }}
			</p>
			<div class="flex flex-wrap gap-3 max-[900px]:justify-center">
				<BaseButton size="lg" pill @click="emit('open-auth', 'register')">{{ t('landing.hero.playNow') }}</BaseButton>
				<BaseButton variant="outline" size="lg" pill @click="scrollToHowItWorks">{{ t('landing.hero.howItWorks') }}</BaseButton>
			</div>
		</div>
		<HeroVisual class="max-[900px]:-order-1" />
	</section>
</template>

<script setup lang="ts">
import BaseButton from '../base/BaseButton.vue';
import { t } from '../../i18n';
import HeroVisual from './HeroVisual.vue';

const emit = defineEmits<{ 'open-auth': [tab: 'login' | 'register'] }>();

function scrollToHowItWorks() {
	document.getElementById('how-it-works')?.scrollIntoView();
}
</script>
