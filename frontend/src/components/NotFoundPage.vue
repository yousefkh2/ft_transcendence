<template>
	<main id="main" class="flex flex-col items-center justify-center gap-3 min-h-screen px-4 py-8 text-center bg-surface text-on-surface font-display" tabindex="-1">
		<BrandBolt class="mb-2" />
		<span class="font-mono text-sm font-bold tracking-[0.1em] text-primary">404</span>
		<h1 class="m-0 text-[28px] leading-[0.95] font-extrabold">{{ t('notFound.title') }}</h1>
		<p class="m-0 text-on-surface-variant">{{ t('notFound.text') }}</p>
		<BaseButton to="/" class="mt-4">{{ t('notFound.home') }}</BaseButton>
	</main>
</template>

<script setup lang="ts">
import BaseButton from './base/BaseButton.vue';
import BrandBolt from './base/BrandBolt.vue';
import { t } from '../i18n';
</script>
