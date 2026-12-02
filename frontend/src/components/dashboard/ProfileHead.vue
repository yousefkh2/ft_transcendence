<template>
	<BaseCard class="flex items-center gap-5 max-[720px]:flex-wrap">
		<template v-if="name">
			<BaseAvatar :name="name" :src="src" size="lg" variant="gradient" :status="status" />
			<div class="flex-1 min-w-0">
				<h1 class="mt-0 mx-0 mb-1.5 text-[26px] font-extrabold leading-[1.1] tracking-[-0.02em] overflow-hidden text-ellipsis max-[720px]:text-[22px]">{{ name }}</h1>
				<slot />
			</div>
		</template>
		<template v-else>
			<BaseSkeleton shape="circle" width="72px" height="72px" />
			<div class="flex-1 min-w-0" role="status">
				<h1 class="sr-only">{{ t('profile.loading') }}</h1>
				<BaseSkeleton width="180px" height="26px" class="mb-2.5 max-w-full" />
				<BaseSkeleton width="240px" height="0.8em" />
			</div>
		</template>
		<!-- Below 720px the buttons get their own line, so name and email keep the full width in every language. -->
		<div v-if="name && $slots.actions" class="flex-none max-[720px]:basis-full">
			<slot name="actions" />
		</div>
	</BaseCard>
</template>

<script setup lang="ts">
import BaseAvatar from '../base/BaseAvatar.vue';
import BaseCard from '../base/BaseCard.vue';
import BaseSkeleton from '../base/BaseSkeleton.vue';
import { t } from '../../i18n';

defineProps<{ name?: string; src?: string; status?: 'online' | 'offline' }>();
</script>
