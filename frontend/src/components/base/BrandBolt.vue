<template>
	<div
		class="bg-[linear-gradient(160deg,var(--color-secondary-container)_0%,var(--color-tertiary)_45%,var(--color-primary-container)_100%)] [clip-path:polygon(55%_0%,25%_55%,45%_55%,35%_100%,80%_40%,55%_40%,70%_0%)]"
		:class="size === 'lg' ? 'w-[170px] h-[270px]' : 'w-[30px] h-12'"
		aria-hidden="true"
	></div>
</template>

<script setup lang="ts">
withDefaults(defineProps<{ size?: 'sm' | 'lg' }>(), { size: 'sm' });
</script>
