<template>
	<span
		class="block flex-none bg-[rgba(118,117,134,0.14)] animate-skeleton motion-reduce:animate-none"
		:class="SHAPES[shape]"
		:style="{ width, height }"
		aria-hidden="true"
	></span>
</template>

<script setup lang="ts">
// A gray placeholder in the shape of content that is still loading. It is hidden from screen readers:
// the surrounding loading area announces "Loading ..." once instead.
withDefaults(
	defineProps<{
		shape?: 'text' | 'circle' | 'block';
		width?: string;
		height?: string;
	}>(),
	{ shape: 'text', width: '100%', height: undefined },
);

const SHAPES = {
	text: 'h-[0.8em] rounded-[6px]',
	circle: 'rounded-pill',
	block: 'rounded-[13px]',
};
</script>
