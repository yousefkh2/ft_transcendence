<template>
	<BaseCard tag="section" aria-labelledby="delete-account-title">
		<h2 id="delete-account-title" class="mt-0 mx-0 mb-1.5 text-lg font-extrabold">{{ t('deleteAccount.title') }}</h2>
		<p class="mt-0 mx-0 mb-4 max-w-[560px] text-[13.5px] leading-[1.5] text-on-surface-variant">{{ t('deleteAccount.text') }}</p>

		<BaseButton v-if="!open" variant="outline" size="sm" pill class="text-error! border-[rgba(209,53,43,0.35)]!" @click="open = true">
			{{ t('deleteAccount.start') }}
		</BaseButton>

		<form v-else class="grid gap-3.5 max-w-[360px]" novalidate @submit.prevent="submit">
			<BaseInput
				v-model="password"
				:label="t('deleteAccount.confirmLabel')"
				type="password"
				autocomplete="current-password"
				:error="error"
			/>
			<div class="flex flex-wrap gap-2.5">
				<BaseButton type="submit" variant="danger" size="sm" pill :disabled="deleting">
					{{ deleting ? t('deleteAccount.deleting') : t('deleteAccount.confirm') }}
				</BaseButton>
				<BaseButton variant="outline" size="sm" pill :disabled="deleting" @click="cancel">{{ t('common.cancel') }}</BaseButton>
			</div>
		</form>
	</BaseCard>
</template>

<script setup lang="ts">
import { ref } from 'vue';
import { ApiError } from '../../api/client';
import { deleteAccount } from '../../api/users';
import { logout } from '../../auth/logout';
import BaseButton from '../base/BaseButton.vue';
import BaseCard from '../base/BaseCard.vue';
import BaseInput from '../base/BaseInput.vue';
import { t } from '../../i18n';

const open = ref(false);
const password = ref('');
const error = ref('');
const deleting = ref(false);

function cancel() {
	open.value = false;
	password.value = '';
	error.value = '';
}

async function submit() {
	if (!password.value) {
		error.value = t('validation.enterPassword');
		return;
	}
	deleting.value = true;
	error.value = '';
	try {
		await deleteAccount(password.value);
		await logout();
	} catch (err) {
		error.value =
			err instanceof ApiError && err.status === 403 ? t('apiErrors.incorrectPassword') : t('deleteAccount.error');
	} finally {
		deleting.value = false;
	}
}
</script>
