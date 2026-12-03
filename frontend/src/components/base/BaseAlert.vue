<template>
	<div
		class="flex flex-wrap items-center justify-between gap-x-3.5 gap-y-1.5 font-semibold leading-[1.4]"
		:class="[SIZES[size], VARIANTS[variant]]"
		:role="variant === 'error' ? 'alert' : 'status'"
	>
		<p class="flex items-start gap-2 m-0">
			<!-- mt-px lines the icon up with the first line of text. -->
			<BaseIcon :name="ICONS[variant]" :size="size === 'md' ? 18 : 16" class="mt-px" />
			<span><slot /></span>
		</p>
		<button
			v-if="onRetry"
			type="button"
			class="px-3 py-1 border border-current rounded-pill bg-transparent text-inherit font-[inherit] leading-[inherit] text-[12.5px] font-bold cursor-pointer hover:bg-error-container focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-current"
			@click="onRetry"
		>{{ t('common.tryAgain') }}</button>
	</div>
</template>

<script setup lang="ts">
import BaseIcon from './BaseIcon.vue';
import { t } from '../../i18n';

const ICONS = { error: 'alert-circle', success: 'check-circle', info: 'info' } as const;

const SIZES = {
	sm: 'px-3.5 py-2.5 rounded-sm text-sm',
	md: 'px-5 py-4 rounded-md text-md',
};

const VARIANTS = {
	error: 'bg-error-container text-error',
	success: 'bg-success-container text-on-success-container',
	info: 'bg-fill-muted text-on-surface-variant',
};

withDefaults(
	defineProps<{
		variant?: 'error' | 'success' | 'info';
		size?: 'sm' | 'md';
		// Listening to @retry shows a "Try again" button.
		onRetry?: () => void;
	}>(),
	{ variant: 'error', size: 'sm', onRetry: undefined },
);
</script>
