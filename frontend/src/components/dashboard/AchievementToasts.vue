<template>
	<div class="fixed right-5 bottom-5 z-[60] grid gap-2.5 w-[min(360px,calc(100vw-32px))]" aria-live="polite" aria-atomic="false">
		<TransitionGroup
			enter-active-class="transition-[opacity,transform] duration-[250ms] ease-[ease] motion-reduce:transition-none"
			leave-active-class="transition-[opacity,transform] duration-[250ms] ease-[ease] motion-reduce:transition-none"
			enter-from-class="opacity-0 [transform:translateY(12px)]"
			leave-to-class="opacity-0 [transform:translateY(12px)]"
		>
			<div v-for="a in visible" :key="a.id" class="flex items-start gap-3 p-3.5 rounded-lg bg-surface-inverse text-[#fff] shadow-md">
				<span class="grid place-items-center w-10 h-10 shrink-0 rounded-sm bg-[linear-gradient(135deg,var(--color-primary),var(--color-primary-container))]" aria-hidden="true"><BaseIcon :name="ACHIEVEMENT_ICONS[a.id]" :size="20" /></span>
				<div class="flex-1 min-w-0">
					<p class="m-0 font-mono text-2xs font-bold tracking-[0.08em] uppercase text-[#b9baff]">{{ t('achievements.toastTitle') }}</p>
					<p class="m-0 font-extrabold text-[15px]">{{ t(`achievements.items.${a.id}.title`) }}</p>
					<p class="m-0 text-[12.5px] text-[rgba(255,255,255,0.8)]">{{ t(`achievements.items.${a.id}.text`) }}</p>
				</div>
				<button type="button" class="border-none bg-transparent text-[rgba(255,255,255,0.8)] cursor-pointer p-0.5 rounded-[6px] focus-visible:outline-2 focus-visible:outline-[#fff]" :aria-label="t('common.close')" @click="dismiss(a.id)">
					<BaseIcon name="close" :size="16" />
				</button>
			</div>
		</TransitionGroup>
	</div>
</template>

<script setup lang="ts">
import { onMounted, onUnmounted, ref } from 'vue';
import { fetchMyAchievements, markAchievementsSeen, type Achievement } from '../../api/progress';
import { ACHIEVEMENT_ICONS } from '../../constants/achievements';
import { t } from '../../i18n';
import BaseIcon from '../base/BaseIcon.vue';

// Shows newly unlocked achievements once, for example after coming back from a round.
const AUTO_HIDE_MS = 8000;

const visible = ref<Achievement[]>([]);
const timers: ReturnType<typeof setTimeout>[] = [];

function dismiss(id: string) {
	visible.value = visible.value.filter((a) => a.id !== id);
}

onMounted(async () => {
	try {
		const fresh = (await fetchMyAchievements()).filter((a) => a.new);
		if (!fresh.length) return;
		visible.value = fresh;
		fresh.forEach((a, i) => timers.push(setTimeout(() => dismiss(a.id), AUTO_HIDE_MS + i * 1500)));
		await markAchievementsSeen();
	} catch {
		// Not important enough to show an error: they are still listed on the profile.
	}
});

onUnmounted(() => timers.forEach(clearTimeout));
</script>
