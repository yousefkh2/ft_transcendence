<template>
	<div class="flex flex-col gap-1.5">
		<label :for="selectId" class="text-sm font-semibold text-on-surface-variant">{{ label }}</label>
		<select :id="selectId" v-model="model" v-bind="$attrs" class="h-[47px] px-3.5 rounded-md border border-border-strong bg-surface-raised font-display text-md text-on-surface transition-[border-color] duration-200 ease-[ease] focus:outline-none focus:border-primary focus:shadow-[0_0_0_3px_var(--color-focus-ring)]">
			<option v-for="option in options" :key="option.value" :value="option.value" :disabled="option.disabled">
				{{ option.label }}
			</option>
		</select>
	</div>
</template>

<script setup lang="ts">
import { useId } from 'vue';

defineOptions({ inheritAttrs: false });

defineProps<{
	label: string;
	options: { value: string; label: string; disabled?: boolean }[];
}>();

const model = defineModel<string>({ default: '' });

const selectId = useId();
</script>
