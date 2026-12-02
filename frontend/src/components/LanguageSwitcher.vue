<template>
	<div class="relative inline-flex items-center gap-1.5 px-2.5 h-[34px] rounded-pill border border-border-strong bg-surface-raised text-on-surface-variant focus-within:outline-2 focus-within:outline-offset-2 focus-within:outline-primary">
		<BaseIcon name="globe" :size="16" />
		<!-- Named directly: a wrapping <label> would add all option names to the select's name. -->
		<select class="appearance-none border-none bg-transparent text-inherit font-[inherit] leading-[inherit] text-sm font-bold cursor-pointer focus:outline-none" name="language" :value="locale" :aria-label="t('common.language')" @change="onChange">
			<option v-for="option in LOCALES" :key="option.code" :value="option.code" :lang="option.code">
				{{ option.name }}
			</option>
		</select>
	</div>
</template>

<script setup lang="ts">
import { LOCALES, locale, setLocale, t, type Locale } from '../i18n';
import BaseIcon from './base/BaseIcon.vue';

// Each language is listed in its own name, so people find theirs whatever is selected.
function onChange(event: Event) {
	setLocale((event.target as HTMLSelectElement).value as Locale);
}
</script>
