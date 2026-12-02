<template>
	<component :is="tag" class="bg-surface-raised border border-border-strong" :class="SIZES[size]">
		<slot />
	</component>
</template>

<script setup lang="ts">
withDefaults(
	defineProps<{
		tag?: string;
		size?: 'sm' | 'md' | 'lg';
	}>(),
	{ tag: 'div', size: 'md' },
);

const SIZES = {
	sm: 'p-5.5 rounded-[16px]',
	md: 'p-6.5 rounded-[18px] max-[720px]:p-5',
	lg: 'p-7 rounded-[16px] max-[720px]:p-5',
};
</script>
