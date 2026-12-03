<template>
	<div
		class="relative flex-none grid place-items-center rounded-pill text-on-primary font-extrabold"
		:class="[SIZES[size], VARIANTS[variant]]"
		:title="name"
	>
		<img v-if="src && !failed" :src="src" alt="" class="w-full h-full rounded-[inherit] object-cover" @error="failed = true" />
		<template v-else>{{ initial }}</template>
		<span
			v-if="status"
			class="absolute rounded-pill border-solid border-surface-raised"
			:class="[size === 'lg' ? 'right-0.5 bottom-0.5 w-4 h-4 border-[3px]' : '-right-px -bottom-px w-[11px] h-[11px] border-2', status === 'online' ? 'bg-success' : 'bg-outline']"
			aria-hidden="true"
		></span>
	</div>
</template>

<script setup lang="ts">
import { computed, ref, watch } from 'vue';

const props = withDefaults(
	defineProps<{
		name?: string;
		// Profile picture URL. The initial is shown without one or when it fails to load.
		src?: string;
		size?: 'sm' | 'md' | 'lg';
		variant?: 'solid' | 'gradient';
		// Only a visual hint: show the status as text next to the avatar for screen readers.
		status?: 'online' | 'offline';
	}>(),
	{ size: 'sm', variant: 'solid' },
);

const SIZES = {
	sm: 'w-[34px] h-[34px] text-sm',
	md: 'w-9 h-9 text-md',
	lg: 'w-[72px] h-[72px] text-[28px]',
};

const VARIANTS = {
	solid: 'bg-primary',
	gradient: 'bg-[linear-gradient(135deg,var(--color-primary),var(--color-primary-container))]',
};

const initial = computed(() => props.name?.[0]?.toUpperCase() ?? '?');

const failed = ref(false);
watch(
	() => props.src,
	() => (failed.value = false),
);
</script>
