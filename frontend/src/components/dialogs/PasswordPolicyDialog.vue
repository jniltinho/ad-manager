<script setup>
// The domain's default password policy, opened from Users; saving asks for confirmation and closes the dialog.
import { ref } from 'vue'
import { t } from '../../i18n'
import Modal from '../Modal.vue'
import PasswordPolicyForm from '../PasswordPolicyForm.vue'

const emit = defineEmits(['close'])
const form = ref(null)
</script>

<template>
  <Modal
    :title="t('Domain\'s default password policy')"
    wide
    :busy="!form?.p || form.busy"
    :locked="!!form?.busy"
    :ok="t('Save policy')"
    @close="emit('close')"
    @submit="form.save()"
  >
    <PasswordPolicyForm ref="form" @saved="emit('close')" />
  </Modal>
</template>
