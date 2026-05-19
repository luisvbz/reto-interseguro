<script setup lang="ts">
import { ref } from 'vue'

const props = defineProps<{
  apiBaseUrl: string
}>()

const emit = defineEmits<{
  (e: 'login-success', token: string): void
  (e: 'update:apiBaseUrl', url: string): void
}>()

const username = ref('')
const password = ref('')
const error = ref('')
const loading = ref(false)

const handleLogin = async () => {
  if (!username.value || !password.value) {
    error.value = 'Por favor complete todos los campos.'
    return
  }

  error.value = ''
  loading.value = true

  try {
    const response = await fetch(`${props.apiBaseUrl}/login`, {
      method: 'POST',
      headers: {
        'Content-Type': 'application/json',
      },
      body: JSON.stringify({
        username: username.value,
        password: password.value,
      }),
    })

    if (!response.ok) {
      const data = await response.json().catch(() => ({}))
      throw new Error(data.error || 'Credenciales inválidas')
    }

    const data = await response.json()
    if (data.token) {
      emit('login-success', data.token)
    } else {
      throw new Error('Token no recibido de la API')
    }
  } catch (err: any) {
    error.value = err.message || 'Error de conexión con el servidor.'
  } finally {
    loading.value = false
  }
}
</script>

<template>
  <div class="login-layout">
    <div class="header">
      <h1>Reto Interseguro</h1>
      <p>Inicie sesión para acceder a la descomposición QR</p>
    </div>

    <div v-if="error" class="alert alert-danger">
      <span>{{ error }}</span>
    </div>

    <form @submit.prevent="handleLogin">
      <div class="form-group">
        <label for="api-url">URL de la API Go</label>
        <input
          id="api-url"
          type="text"
          class="input-control"
          :value="props.apiBaseUrl"
          @input="$emit('update:apiBaseUrl', ($event.target as HTMLInputElement).value)"
          required
        />
      </div>

      <div class="form-group">
        <label for="username">Usuario</label>
        <input
          id="username"
          type="text"
          class="input-control"
          v-model="username"
          placeholder="admin"
          required
        />
      </div>

      <div class="form-group">
        <label for="password">Contraseña</label>
        <input
          id="password"
          type="password"
          class="input-control"
          v-model="password"
          placeholder="••••••"
          required
        />
      </div>

      <button type="submit" class="btn" style="width: 100%; margin-top: 8px;" :disabled="loading">
        <span v-if="loading" class="spinner"></span>
        <span>{{ loading ? 'Iniciando sesión...' : 'Ingresar' }}</span>
      </button>
    </form>
  </div>
</template>
