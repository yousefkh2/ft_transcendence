<template>
	<!-- Overlay and dialog are created on every open, so their animations play each time it opens. -->
	<div
		v-if="open"
		class="fixed inset-0 z-[200] flex items-center justify-center p-4 bg-[rgba(10,12,28,0.6)] backdrop-blur-[6px] animate-overlay-in motion-reduce:animate-none"
		@click.self="close"
	>
		<div
			ref="dialogEl"
			class="relative w-full max-w-[400px] max-h-full overflow-y-auto px-9 py-10 rounded-[28px] bg-[rgba(255,255,255,0.86)] backdrop-blur-[20px] border border-[rgba(255,255,255,0.5)] shadow-lg animate-modal-in motion-reduce:animate-none [@media(max-height:800px)]:py-7"
			role="dialog"
			aria-modal="true"
			:aria-labelledby="labelledby"
		>
			<button
				type="button"
				class="absolute top-4 right-4 z-[2] w-8 h-8 flex items-center justify-center border-none rounded-[50%] bg-[rgba(17,28,45,0.06)] text-on-surface-variant cursor-pointer transition-[background] duration-150 ease-[ease] hover:bg-[rgba(17,28,45,0.12)]"
				:aria-label="t('common.close')"
				@click="close"
			>
				<BaseIcon name="close" :size="16" />
			</button>
			<slot />
		</div>
	</div>
</template>

<script setup lang="ts">
import { ref } from 'vue';
import { useDialog } from '../../composables/useDialog';
import BaseIcon from './BaseIcon.vue';
import { t } from '../../i18n';

// A centered dialog over a blurred page. Escape, the close button and a click outside close it.
// labelledby is the id of the dialog's heading, which screen readers read as its name.
defineProps<{ labelledby: string }>();
const open = defineModel<boolean>('open', { default: false });

const dialogEl = ref<HTMLElement | null>(null);

function close() {
	open.value = false;
}

useDialog(open, dialogEl, close);
</script>
