<template>
	<footer class="border-t border-border px-10 py-12">
		<div class="max-w-[1200px] mx-auto">
			<div class="grid grid-cols-[minmax(240px,1.3fr)_minmax(200px,1fr)] gap-8 max-[640px]:grid-cols-1">
				<div>
					<div class="flex items-center gap-2.5 mb-3">
						<img :src="logo" alt="LingoDash Logo" class="w-[30px] h-[30px]" />
						<span class="font-display font-bold text-[16px] text-on-surface">LingoDash</span>
					</div>
					<p class="max-w-[420px] text-[13.5px] leading-[1.5] text-outline m-0">{{ t('landing.footer.text') }}</p>
				</div>

				<nav class="flex flex-wrap items-start gap-5" :aria-label="t('landing.nav.footer')">
					<a href="#how-it-works" class="text-[13.5px] font-semibold text-on-surface-variant no-underline hover:text-on-surface">{{ t('landing.nav.howItWorks') }}</a>
					<a href="#game-modes" class="text-[13.5px] font-semibold text-on-surface-variant no-underline hover:text-on-surface">{{ t('landing.nav.gameModes') }}</a>
					<a href="#gamification" class="text-[13.5px] font-semibold text-on-surface-variant no-underline hover:text-on-surface">{{ t('landing.nav.gamification') }}</a>
				</nav>
			</div>

			<div class="flex flex-wrap items-center justify-between gap-3 mt-8 pt-5 border-t border-border-subtle">
				<span class="text-[12.5px] text-outline">{{ t('landing.footer.rights') }}</span>
				<nav class="flex flex-wrap gap-x-5 gap-y-2" :aria-label="t('landing.nav.legal')">
					<RouterLink to="/privacy" class="text-[12.5px] font-semibold text-outline no-underline hover:text-on-surface">{{ t('common.privacyPolicy') }}</RouterLink>
					<RouterLink to="/terms" class="text-[12.5px] font-semibold text-outline no-underline hover:text-on-surface">{{ t('common.termsOfService') }}</RouterLink>
				</nav>
			</div>
		</div>
	</footer>
</template>

<script setup lang="ts">
import logo from '../../images/logo-transparent.png';
import { t } from '../../i18n';
</script>
