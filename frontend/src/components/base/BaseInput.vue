<template>
	<div v-if="label" class="flex flex-col gap-1.5">
		<label :for="inputId" class="text-sm font-semibold text-on-surface-variant">{{ label }}</label>
		<input
			:id="inputId"
			v-model="model"
			v-bind="$attrs"
			:class="inputClasses"
			:aria-invalid="error ? 'true' : undefined"
			:aria-describedby="error || hint ? messageId : undefined"
		/>
		<span v-if="error" :id="messageId" class="text-xs leading-[1.4] font-semibold text-error">{{ error }}</span>
		<span v-else-if="hint" :id="messageId" class="text-xs leading-[1.4] text-outline">{{ hint }}</span>
	</div>
	<input
		v-else
		v-model="model"
		v-bind="$attrs"
		:class="inputClasses"
		:aria-invalid="error ? 'true' : undefined"
	/>
</template>

<script setup lang="ts">
import { computed, useId } from 'vue';

defineOptions({ inheritAttrs: false });

const props = withDefaults(
	defineProps<{
		label?: string;
		size?: 'sm' | 'md';
		error?: string;
		hint?: string;
	}>(),
	{ size: 'md' },
);

const model = defineModel<string>({ default: '' });

const inputId = useId();
const messageId = `${inputId}-message`;

// The border color comes only from the state, so two border colors never compete.
const inputClasses = computed(() => [
	'px-3.5 rounded-md border bg-surface-raised font-display text-md text-on-surface transition-[border-color] duration-200 ease-[ease] focus:outline-none',
	props.size === 'sm' ? 'h-11' : 'h-[47px]',
	props.error
		? 'border-error focus:shadow-[0_0_0_3px_rgba(209,53,43,0.15)]'
		: 'border-border-strong focus:border-primary focus:shadow-[0_0_0_3px_var(--color-focus-ring)]',
]);
</script>
