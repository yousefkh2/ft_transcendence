<template>
	<section id="game-modes" class="max-w-[1200px] mx-auto px-10 py-16 max-[900px]:px-4 max-[900px]:py-12">
		<div class="max-w-[620px] mt-0 mx-auto mb-12 text-center">
			<BaseEyebrow>{{ t('landing.modes.eyebrow') }}</BaseEyebrow>
			<h2 class="text-[clamp(28px,4vw,40px)] font-extrabold tracking-[-0.02em] leading-[1.15] mt-3 mb-0 mx-0">{{ t('landing.modes.title') }}</h2>
		</div>

		<div class="grid grid-cols-2 items-center gap-10 bg-surface-inverse rounded-[24px] p-12 max-[900px]:grid-cols-1 max-[900px]:px-6 max-[900px]:py-8">
			<div>
				<h3 class="text-[clamp(24px,3vw,32px)] font-extrabold text-on-primary mt-0 mx-0 mb-3">{{ t('landing.modes.apartmentTitle') }}</h3>
				<p class="max-w-[420px] text-[rgba(255,255,255,0.65)] text-[15px] leading-[1.6] mt-0 mx-0 mb-6">{{ t('landing.modes.apartmentText') }}</p>
				<div class="flex flex-col gap-2.5">
					<div v-for="role in roles" :key="role.name" class="flex flex-wrap items-baseline gap-2.5 px-4 py-2.5 rounded-md bg-[rgba(255,255,255,0.06)] border border-[rgba(255,255,255,0.1)]">
						<span class="font-mono font-bold text-sm tracking-[0.04em] uppercase text-secondary-container">{{ t(role.name) }}</span>
						<span class="text-[13.5px] text-[rgba(255,255,255,0.6)]">{{ t(role.description) }}</span>
					</div>
				</div>
			</div>

			<div class="relative flex aspect-[8/5] rounded-[16px] overflow-hidden shadow-[0_30px_60px_rgba(0,0,0,0.35)]">
				<div class="relative flex-1 overflow-hidden">
					<img :src="livingroomBg" alt="" class="absolute inset-0 w-full h-full object-cover object-[35%_65%]" />
					<img :src="lamp" alt="" class="absolute [image-rendering:pixelated] drop-shadow-[0_8px_10px_rgba(0,0,0,0.35)] w-[16%] left-[10%] bottom-[16%]" />
					<img :src="sofa" alt="" class="absolute [image-rendering:pixelated] drop-shadow-[0_8px_10px_rgba(0,0,0,0.35)] w-[46%] left-[28%] bottom-[12%]" />
					<img :src="plant" alt="" class="absolute [image-rendering:pixelated] drop-shadow-[0_8px_10px_rgba(0,0,0,0.35)] w-[18%] left-[76%] bottom-[15%]" />
					<span class="absolute bottom-2 left-1/2 -translate-x-1/2 z-[3] px-2.5 py-[3px] rounded-pill bg-[rgba(0,0,0,0.45)] font-mono text-[10px] font-bold tracking-[0.08em] uppercase text-on-primary">{{ t('landing.modes.onSite') }}</span>
				</div>
				<div class="w-[3px] bg-[rgba(255,255,255,0.25)] z-[2]"></div>
				<div class="relative flex-1 overflow-hidden">
					<img :src="missionControlBg" alt="" class="absolute inset-0 w-full h-full object-cover object-[center_30%]" />
					<span class="absolute font-mono font-bold italic text-[clamp(11px,1.6vw,14px)] top-[32%] left-[10%] text-error -rotate-3">plant → right of sofa</span>
					<span class="absolute font-mono font-bold italic text-[clamp(11px,1.6vw,14px)] top-1/2 left-[14%] text-[#2854c4] rotate-2">lamp → left of sofa</span>
					<span class="absolute bottom-2 left-1/2 -translate-x-1/2 z-[3] px-2.5 py-[3px] rounded-pill bg-[rgba(0,0,0,0.45)] font-mono text-[10px] font-bold tracking-[0.08em] uppercase text-on-primary">{{ t('landing.modes.missionControl') }}</span>
				</div>
			</div>
		</div>

		<div class="flex flex-wrap justify-center gap-3 mt-8">
			<span v-for="mode in futureModes" :key="mode" class="inline-flex items-center gap-2 px-5 py-2.5 rounded-pill border-[1.5px] border-dashed border-outline text-on-surface-variant text-md font-semibold">
				{{ t(mode) }} <em class="not-italic font-mono text-[10px] font-bold tracking-[0.08em] uppercase text-primary">{{ t('landing.modes.soon') }}</em>
			</span>
		</div>
	</section>
</template>

<script setup lang="ts">
import BaseEyebrow from '../base/BaseEyebrow.vue';
import { t } from '../../i18n';
import livingroomBg from '../../images/livingroom/livingroom_background.png';
import missionControlBg from '../../images/livingroom/mission_control_background.png';
import sofa from '../../images/livingroom/sofa.png';
import plant from '../../images/livingroom/plant.png';
import lamp from '../../images/livingroom/lamp.png';

const roles = [
	{ name: 'landing.modes.onSite', description: 'landing.modes.onSiteText' },
	{ name: 'landing.modes.missionControl', description: 'landing.modes.missionControlText' },
] as const;

const futureModes = ['landing.modes.marketHaggling', 'landing.modes.doctorsVisit', 'landing.modes.jobInterview'] as const;
</script>
