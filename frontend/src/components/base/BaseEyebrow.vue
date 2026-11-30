<template>
	<span class="font-mono font-bold tracking-[0.1em] uppercase" :class="VARIANTS[variant]"><slot /></span>
</template>

<script setup lang="ts">
withDefaults(defineProps<{ variant?: 'plain' | 'chip' }>(), { variant: 'plain' });

const VARIANTS = {
	plain: 'inline-block mt-0 mx-0 mb-2.5 text-sm text-primary',
	chip: 'inline-flex mb-3.5 px-3 py-[5px] rounded-pill bg-[rgba(255,255,255,0.14)] text-2xs text-on-primary',
};
</script>
