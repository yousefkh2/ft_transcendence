<template>
	<a href="#main" class="fixed top-3 left-3 z-[100] px-4 py-2.5 rounded-sm bg-surface-inverse text-on-primary font-bold text-[14px] no-underline -translate-y-[200%] focus:translate-y-0" @click.prevent="skipToContent">{{ t('common.skipToContent') }}</a>
	<RouterView />
	<!-- Single-page navigation does not load a new page, so screen readers would not notice it otherwise. -->
	<p class="sr-only" aria-live="polite">{{ announcement }}</p>
</template>

<script setup lang="ts">
import { nextTick, ref, watch } from 'vue';
import { useRoute, useRouter } from 'vue-router';
import { locale, t } from './i18n';
import { updateTitle } from './router';

const announcement = ref('');

// Every page marks its main content with id="main" and tabindex="-1", so it can take focus.
function skipToContent() {
	document.getElementById('main')?.focus();
}

// The browser tab title follows a language switch too.
const route = useRoute();
watch(locale, () => updateTitle(route));

useRouter().afterEach((_to, from) => {
	// The first page load is announced by the browser itself.
	if (!from.matched.length) return;
	nextTick(() => (announcement.value = document.title));
});
</script>
