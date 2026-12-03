<template>
	<RouterLink v-if="to" :to="to" :class="classes">
		<slot />
	</RouterLink>
	<button v-else :type="type" :class="classes">
		<slot />
	</button>
</template>

<script setup lang="ts">
import { computed } from 'vue';
import type { RouteLocationRaw } from 'vue-router';

const props = withDefaults(
	defineProps<{
		variant?: 'primary' | 'gradient' | 'outline' | 'ghost' | 'danger';
		size?: 'sm' | 'md' | 'lg';
		pill?: boolean;
		block?: boolean;
		to?: RouteLocationRaw;
		type?: 'button' | 'submit';
	}>(),
	{ variant: 'primary', size: 'md', pill: false, block: false, type: 'button' },
);

const BASE =
	'inline-flex items-center justify-center gap-2 font-display font-bold no-underline whitespace-nowrap cursor-pointer ' +
	'transition-[transform,translate,box-shadow,filter,background] duration-150 ease-[ease] ' +
	'focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-primary ' +
	'disabled:opacity-60 disabled:cursor-not-allowed';

const SIZES = {
	sm: 'h-[30px] px-3.5 text-xs',
	md: 'h-11 px-5 text-md',
	lg: 'h-12 px-6 text-[15px]',
};

// Lifts on hover; not-disabled also covers links, which have no :enabled state.
const LIFT =
	'not-disabled:hover:-translate-y-0.5 not-disabled:hover:shadow-[0_10px_24px_-6px_rgba(70,72,212,0.5)] not-disabled:active:translate-y-0';
const QUIET_HOVER = 'not-disabled:hover:bg-[rgba(17,28,45,0.06)]';

const VARIANTS = {
	primary: `border-none bg-primary text-on-primary ${LIFT}`,
	gradient:
		'border-none bg-transparent bg-[linear-gradient(135deg,var(--color-primary),var(--color-primary-container))] text-on-primary ' +
		`shadow-[0_10px_24px_-8px_rgba(70,72,212,0.55)] ${LIFT} not-disabled:hover:brightness-[1.08]`,
	outline: `border-[1.5px] border-solid border-[rgba(118,117,134,0.35)] bg-transparent text-on-surface ${QUIET_HOVER}`,
	ghost: `border-none bg-transparent text-on-surface ${QUIET_HOVER}`,
	danger: 'border-none bg-error text-on-primary not-disabled:hover:brightness-[1.08]',
};

// One class per property, so no two utilities compete (Tailwind decides by its own order, not the class order).
const classes = computed(() => [
	BASE,
	SIZES[props.size],
	VARIANTS[props.variant],
	props.pill ? 'rounded-pill' : 'rounded-md',
	{ 'w-full': props.block },
]);
</script>
