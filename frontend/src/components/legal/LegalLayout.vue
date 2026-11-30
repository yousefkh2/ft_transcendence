<template>
	<div class="min-h-screen flex flex-col bg-surface text-on-surface font-display">
		<header class="sticky top-0 z-10 flex items-center justify-between gap-4 px-8 py-3.5 bg-[rgba(249,249,255,0.85)] backdrop-blur-md border-b border-border max-[640px]:px-4 max-[480px]:flex-wrap">
			<RouterLink to="/" class="flex items-center gap-2.5 no-underline" :aria-label="t('legal.home')">
				<img :src="logo" alt="" class="w-[34px] h-[34px] object-contain" />
				<span class="font-extrabold text-lg max-[400px]:hidden">LingoDash</span>
			</RouterLink>
			<div class="flex items-center gap-2.5 max-[480px]:flex-wrap max-[480px]:justify-end max-[480px]:ml-auto">
				<LanguageSwitcher />
				<BaseButton to="/" variant="ghost" pill>{{ t('legal.back') }}</BaseButton>
			</div>
		</header>

		<main id="main" class="flex-1 w-full max-w-[760px] mx-auto px-6 pt-12 pb-16 max-[640px]:px-4 max-[640px]:pt-8 max-[640px]:pb-12" tabindex="-1">
			<BaseAlert v-if="locale !== 'en'" variant="info" class="mb-7">{{ t('legal.englishOnly') }}</BaseAlert>
			<!-- The legal text itself is English only, so screen readers read it with English pronunciation. -->
			<div lang="en">
				<BaseEyebrow>Legal</BaseEyebrow>
				<h1 class="mt-0 mx-0 mb-2 text-[clamp(28px,5vw,38px)] font-extrabold tracking-[-0.02em] leading-[1.15]">{{ title }}</h1>
				<p class="mt-0 mx-0 mb-8 text-[13.5px] text-outline">Last updated: {{ updated }}</p>
				<div class="text-[15px] leading-[1.7] text-on-surface-variant [&_h2]:mt-9 [&_h2]:mb-2.5 [&_h2]:mx-0 [&_h2]:text-[19px] [&_h2]:font-extrabold [&_h2]:leading-[1.3] [&_h2]:text-on-surface [&_h3]:mt-5 [&_h3]:mb-1.5 [&_h3]:mx-0 [&_h3]:text-[15.5px] [&_h3]:font-bold [&_h3]:text-on-surface [&_p]:mt-0 [&_p]:mx-0 [&_p]:mb-3 [&_ul]:mt-0 [&_ul]:mx-0 [&_ul]:mb-3 [&_ul]:pl-[22px] [&_li]:my-1 [&_li]:mx-0 [&_strong]:text-on-surface [&_a]:text-primary [&_a]:font-semibold [&_a]:wrap-anywhere">
					<slot />
				</div>
			</div>
		</main>

		<footer class="flex flex-wrap items-center justify-between gap-3 px-8 py-6 border-t border-border max-[640px]:px-4">
			<nav class="flex flex-wrap justify-center gap-x-5 gap-y-2" :aria-label="t('landing.nav.legal')">
				<RouterLink to="/privacy" class="text-[13.5px] font-semibold text-on-surface-variant no-underline hover:text-primary [&.router-link-active]:text-primary">{{ t('common.privacyPolicy') }}</RouterLink>
				<RouterLink to="/terms" class="text-[13.5px] font-semibold text-on-surface-variant no-underline hover:text-primary [&.router-link-active]:text-primary">{{ t('common.termsOfService') }}</RouterLink>
			</nav>
			<span class="text-[12.5px] text-outline">{{ t('legal.footer') }}</span>
		</footer>
	</div>
</template>

<script setup lang="ts">
import logo from '../../images/logo-transparent.png';
import BaseButton from '../base/BaseButton.vue';
import BaseEyebrow from '../base/BaseEyebrow.vue';
import BaseAlert from '../base/BaseAlert.vue';
import LanguageSwitcher from '../LanguageSwitcher.vue';
import { locale, t } from '../../i18n';

defineProps<{ title: string; updated: string }>();
</script>
