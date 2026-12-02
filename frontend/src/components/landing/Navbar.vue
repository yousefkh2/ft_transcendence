<template>
	<header class="sticky top-0 z-50 flex items-center justify-between gap-6 px-10 py-4 bg-[rgba(249,249,255,0.72)] backdrop-blur-md border-b border-border w-[80vw] m-auto max-[720px]:w-full max-[720px]:gap-3 max-[720px]:px-4 max-[720px]:py-3 max-[560px]:flex-wrap">
		<div class="flex items-center gap-2.5">
			<img :src="logo" alt="LingoDash Logo" class="w-[45px] h-[42px] rounded-md" />
			<span class="font-display font-extrabold text-[18px] tracking-[-0.01em] text-on-surface max-[400px]:hidden">LingoDash</span>
		</div>

		<nav class="flex items-center gap-8 max-[720px]:hidden" :aria-label="t('landing.nav.main')">
			<a href="#how-it-works" class="relative py-1 text-on-surface-variant no-underline font-semibold text-md transition-[color] duration-200 ease-[ease] hover:text-on-surface after:content-[''] after:absolute after:left-0 after:bottom-0 after:w-0 after:h-0.5 after:bg-primary after:transition-[width] after:duration-[250ms] after:ease-[ease] hover:after:w-full">{{ t('landing.nav.howItWorks') }}</a>
			<a href="#game-modes" class="relative py-1 text-on-surface-variant no-underline font-semibold text-md transition-[color] duration-200 ease-[ease] hover:text-on-surface after:content-[''] after:absolute after:left-0 after:bottom-0 after:w-0 after:h-0.5 after:bg-primary after:transition-[width] after:duration-[250ms] after:ease-[ease] hover:after:w-full">{{ t('landing.nav.games') }}</a>
		</nav>

		<!-- Below 560px the switcher and both buttons no longer fit next to the logo and move to their own line. -->
		<div class="flex items-center gap-2 max-[560px]:flex-wrap max-[560px]:justify-end max-[560px]:ml-auto">
			<LanguageSwitcher />
			<BaseButton variant="ghost" pill class="max-[720px]:px-3.5" @click="emit('open-auth', 'login')">{{ t('landing.nav.login') }}</BaseButton>
			<BaseButton pill class="max-[720px]:px-3.5" @click="emit('open-auth', 'register')">{{ t('landing.nav.signUp') }}</BaseButton>
		</div>
	</header>
</template>

<script setup lang="ts">
import BaseButton from '../base/BaseButton.vue';
import LanguageSwitcher from '../LanguageSwitcher.vue';
import { t } from '../../i18n';
import logo from "../../images/logo-transparent.png"

const emit = defineEmits<{ 'open-auth': [tab: 'login' | 'register'] }>();
</script>
