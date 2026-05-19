<script setup lang="ts">
import { ref, watch } from 'vue'
import LoginCard from './components/LoginCard.vue'
import MatrixQR from './components/MatrixQR.vue'

const token = ref(localStorage.getItem('token') || '')
const apiBaseUrl = ref(import.meta.env.VITE_API_BASE_URL || 'http://localhost:3000')

watch(token, (newToken) => {
  if (newToken) {
    localStorage.setItem('token', newToken)
  } else {
    localStorage.removeItem('token')
  }
})

const handleLoginSuccess = (newToken: string) => {
  token.value = newToken
}

const logout = () => {
  token.value = ''
}
</script>

<template>
  <div class="container">
    <MatrixQR v-if="token" :api-base-url="apiBaseUrl" :token="token" @logout="logout" />
    <LoginCard v-else :api-base-url="apiBaseUrl" @login-success="handleLoginSuccess" />
  </div>
</template>
