<script setup lang="ts">
import { ref, watch } from 'vue'

interface AnalysisStats {
  max: number
  min: number
  sum: number
  avg: number
  isQDiagonal: boolean
  isRDiagonal: boolean
}

const props = defineProps<{
  apiBaseUrl: string
  token: string
}>()

const emit = defineEmits<{
  (e: 'logout'): void
}>()

const rows = ref(3)
const cols = ref(3)
const matrix = ref<number[][]>([
  [12, -51, 4],
  [6, 167, -68],
  [-4, 24, -41]
])

const loading = ref(false)
const error = ref('')
const stats = ref<AnalysisStats | null>(null)
const qMatrix = ref<number[][] | null>(null)
const rMatrix = ref<number[][] | null>(null)

const resizeMatrix = () => {
  const newMatrix: number[][] = []
  for (let r = 0; r < rows.value; r++) {
    const newRow: number[] = []
    for (let c = 0; c < cols.value; c++) {
      if (matrix.value[r] && matrix.value[r][c] !== undefined) {
        newRow.push(matrix.value[r][c])
      } else {
        newRow.push(0)
      }
    }
    newMatrix.push(newRow)
  }
  matrix.value = newMatrix
}

watch([rows, cols], () => {
  if (rows.value < 1) rows.value = 1
  if (rows.value > 10) rows.value = 10
  if (cols.value < 1) cols.value = 1
  if (cols.value > 10) cols.value = 10
  resizeMatrix()
})

const handleDimensionChange = () => {
  resizeMatrix()
}

const setIdentity = () => {
  rows.value = 3
  cols.value = 3
  matrix.value = [
    [1, 0, 0],
    [0, 1, 0],
    [0, 0, 1]
  ]
}

const setRandom = () => {
  rows.value = 3
  cols.value = 3
  matrix.value = Array.from({ length: 3 }, () =>
    Array.from({ length: 3 }, () => Math.round((Math.random() * 20 - 10) * 10) / 10)
  )
}

const setExample = () => {
  rows.value = 3
  cols.value = 3
  matrix.value = [
    [12, -51, 4],
    [6, 167, -68],
    [-4, 24, -41]
  ]
}

const qrDecomposition = (A: number[][]) => {
  const m = A.length
  const n = A[0].length
  const Q: number[][] = Array.from({ length: m }, () => Array(n).fill(0))
  const R: number[][] = Array.from({ length: n }, () => Array(n).fill(0))
  const columns: number[][] = []
  for (let j = 0; j < n; j++) {
    const col: number[] = []
    for (let i = 0; i < m; i++) {
      col.push(A[i][j])
    }
    columns.push(col)
  }
  const qCols: number[][] = []
  for (let j = 0; j < n; j++) {
    let u = [...columns[j]]
    for (let i = 0; i < j; i++) {
      const q = qCols[i]
      let dot = 0
      for (let k = 0; k < m; k++) {
        dot += q[k] * columns[j][k]
      }
      R[i][j] = dot
      for (let k = 0; k < m; k++) {
        u[k] -= dot * q[k]
      }
    }
    let norm = 0
    for (let k = 0; k < m; k++) {
      norm += u[k] * u[k]
    }
    norm = Math.sqrt(norm)
    R[j][j] = norm
    const q: number[] = []
    for (let k = 0; k < m; k++) {
      q.push(norm === 0 ? 0 : u[k] / norm)
    }
    qCols.push(q)
  }
  for (let i = 0; i < m; i++) {
    for (let j = 0; j < n; j++) {
      Q[i][j] = qCols[j][i]
    }
  }
  return { Q, R }
}

const submitMatrix = async () => {
  error.value = ''
  stats.value = null
  qMatrix.value = null
  rMatrix.value = null
  loading.value = true

  const numericMatrix = matrix.value.map(row =>
    row.map(val => {
      const num = Number(val)
      return isNaN(num) ? 0 : num
    })
  )

  try {
    const response = await fetch(`${props.apiBaseUrl}/api/qr`, {
      method: 'POST',
      headers: {
        'Content-Type': 'application/json',
        'Authorization': `Bearer ${props.token}`
      },
      body: JSON.stringify({
        matrix: numericMatrix
      })
    })

    if (!response.ok) {
      if (response.status === 401) {
        emit('logout')
        throw new Error('Sesión expirada. Por favor inicie sesión nuevamente.')
      }
      const data = await response.json().catch(() => ({}))
      throw new Error(data.error || 'Ocurrió un error en el servidor.')
    }

    const data = await response.json()

    if (data.stats) {
      stats.value = data.stats
    } else {
      stats.value = data
    }

    if (data.qMatrix && data.rMatrix) {
      qMatrix.value = data.qMatrix
      rMatrix.value = data.rMatrix
    } else {
      const qr = qrDecomposition(numericMatrix)
      qMatrix.value = qr.Q
      rMatrix.value = qr.R
    }
  } catch (err: any) {
    error.value = err.message || 'Error al conectar con la API.'
  } finally {
    loading.value = false
  }
}
</script>

<template>
  <div>
    <div class="navbar">
      <div class="user-info">
        <span class="user-badge">admin</span>
        <span style="color: var(--text-secondary); font-size: 14px;">{{ apiBaseUrl }}</span>
      </div>
      <button @click="$emit('logout')" class="btn btn-danger"
        style="padding: 8px 16px; font-size: 14px; border-radius: 8px;">
        Cerrar Sesión
      </button>
    </div>

    <div class="header">
      <h1>Descomposición QR</h1>
      <p>Configure la matriz e inicie el cálculo mediante las API Go y Node</p>
    </div>

    <div v-if="error" class="alert alert-danger">
      <span>{{ error }}</span>
    </div>

    <div class="workspace-layout">
      <div class="matrix-column">
        <div class="matrix-setup">
          <div class="form-group" style="margin-bottom: 0;">
            <label>Dimensiones (Filas x Columnas)</label>
            <div class="dimension-inputs">
              <input type="number" class="input-control dim-input" v-model.number="rows" min="1" max="10"
                @change="handleDimensionChange" />
              <span style="color: var(--text-secondary);">x</span>
              <input type="number" class="input-control dim-input" v-model.number="cols" min="1" max="10"
                @change="handleDimensionChange" />
            </div>
          </div>

          <div class="form-group" style="margin-bottom: 0; flex-grow: 1; justify-content: flex-end;">
            <label>Plantillas Rápidas</label>
            <div class="preset-buttons">
              <button @click="setExample" class="btn-preset">Clásica 3x3</button>
              <button @click="setIdentity" class="btn-preset">Identidad 3x3</button>
              <button @click="setRandom" class="btn-preset">Aleatoria 3x3</button>
            </div>
          </div>
        </div>

        <div class="matrix-grid-container">
          <div class="matrix-grid" :style="{ gridTemplateColumns: `repeat(${cols}, 70px)` }">
            <template v-for="(row, rIndex) in matrix" :key="'row-' + rIndex">
              <input v-for="(_, cIndex) in row" :key="'cell-' + rIndex + '-' + cIndex" type="number" step="any"
                class="matrix-cell" v-model.number="matrix[rIndex][cIndex]" />
            </template>
          </div>
        </div>

        <div class="actions-row">
          <button @click="submitMatrix" class="btn" :disabled="loading" style="width: 100%;">
            <span v-if="loading" class="spinner"></span>
            <span>{{ loading ? 'Calculando...' : 'Calcular QR' }}</span>
          </button>
        </div>
      </div>

      <div class="results-column">
        <div v-if="stats" class="results-panel">
          <h2>Resultados del Análisis (Node API)</h2>
          <div class="stats-list">
            <div class="stat-item">
              <span class="stat-item-label">Valor Máximo</span>
              <span class="stat-item-value">{{ stats.max }}</span>
            </div>
            <div class="stat-item">
              <span class="stat-item-label">Valor Mínimo</span>
              <span class="stat-item-value">{{ stats.min }}</span>
            </div>
            <div class="stat-item">
              <span class="stat-item-label">Suma de Elementos</span>
              <span class="stat-item-value">{{ stats.sum.toFixed(4) }}</span>
            </div>
            <div class="stat-item">
              <span class="stat-item-label">Promedio de Elementos</span>
              <span class="stat-item-value">{{ stats.avg.toFixed(4) }}</span>
            </div>
            <div class="stat-item">
              <span class="stat-item-label">¿Matriz Q es Diagonal?</span>
              <span class="badge" :class="stats.isQDiagonal ? 'badge-success' : 'badge-danger'">
                {{ stats.isQDiagonal ? 'Sí' : 'No' }}
              </span>
            </div>
            <div class="stat-item">
              <span class="stat-item-label">¿Matriz R es Diagonal?</span>
              <span class="badge" :class="stats.isRDiagonal ? 'badge-success' : 'badge-danger'">
                {{ stats.isRDiagonal ? 'Sí' : 'No' }}
              </span>
            </div>
          </div>
        </div>
        <div v-else class="results-placeholder">
          <p>Configure la matriz y haga clic en <strong>Calcular QR</strong> para ver el análisis aquí.</p>
        </div>
      </div>
    </div>
  </div>
</template>
