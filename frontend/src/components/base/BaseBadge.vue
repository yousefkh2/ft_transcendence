<template>
	<span
		class="inline-flex items-center gap-[5px] px-2.5 py-[3px] rounded-pill text-xs font-bold leading-[1.4] whitespace-nowrap"
		:class="VARIANTS[variant]"
	>
		<BaseIcon v-if="icon" :name="icon" :size="13" />
		<slot />
	</span>
</template>

<script setup lang="ts">
import BaseIcon, { type IconName } from './BaseIcon.vue';

// A small pill for a status or label next to other content, like "Friends" or "Only visible to you".
withDefaults(
	defineProps<{
		variant?: 'neutral' | 'success' | 'primary';
		icon?: IconName;
	}>(),
	{ variant: 'neutral', icon: undefined },
);

const VARIANTS = {
	neutral: 'bg-fill-muted text-outline',
	success: 'bg-success-container text-on-success-container',
	// Solid, so it stays readable on tinted backgrounds too (like the own row in the leaderboard).
	primary: 'bg-primary text-on-primary',
};
</script>
