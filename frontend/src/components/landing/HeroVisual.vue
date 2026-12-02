<template>
	<div class="relative aspect-[4/3] flex items-center justify-center" aria-hidden="true">
		<div class="absolute w-[65%] h-[65%] rounded-[50%] bg-[radial-gradient(circle,var(--color-primary-container)_0%,transparent_70%)] blur-[24px] animate-glow-pulse motion-reduce:[animation-play-state:paused]"></div>
		<BrandBolt size="lg" class="relative shadow-[0_30px_60px_rgba(70,72,212,0.35)] animate-bolt-float motion-reduce:[animation-play-state:paused]" />
		<span
			v-for="(lang, index) in languages"
			:key="lang"
			class="absolute inline-flex items-center justify-center px-4 py-2 rounded-pill bg-surface-raised shadow-[0_8px_20px_rgba(17,28,45,0.14)] font-mono font-bold text-md text-primary animate-chip-bob motion-reduce:[animation-play-state:paused]"
			:class="CHIP_POSITIONS[index]"
			:style="{ animationDelay: `${index * 0.6}s` }"
		>
			{{ lang }}
		</span>
	</div>
</template>

<script setup lang="ts">
import BrandBolt from '../base/BrandBolt.vue';
withDefaults(defineProps<{ languages?: string[] }>(), {
	languages: () => ['DE', 'PL', 'TR'],
});

const CHIP_POSITIONS = ['top-[8%] left-[4%]', 'top-[42%] right-[2%]', 'bottom-[10%] left-[10%]'];
</script>
