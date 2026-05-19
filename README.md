# Reto Técnico - Descomposición QR

## Descripción

Este proyecto implementa un sistema de descomposición QR utilizando una arquitectura basada en microservicios con Go y Node.js.

La aplicación recibe una matriz desde el frontend, realiza la factorización QR utilizando Gonum en la API desarrollada en Go y posteriormente envía las matrices resultantes a una API en Node.js encargada de calcular métricas estadísticas como:

- Valor máximo
- Valor mínimo
- Suma de elementos
- Promedio
- Validación de matrices diagonales

La solución incluye:

- API en Go con Fiber
- API en Node.js con Express
- Autenticación JWT
- Frontend desarrollado con Vue 3
- Contenerización con Docker
- Preparado para despliegue en Railway

---

# Arquitectura

```txt
Frontend (Vue 3)
        ↓
API Go (Fiber + Gonum)
        ↓
API Node.js (Express)
```

---

# Tecnologías Utilizadas

## Backend

- Go
- Fiber
- Gonum
- JWT
- Node.js
- Express

## Frontend

- Vue 3
- Vite

## DevOps

- Docker
- Docker Compose

---

# Funcionalidades

- Factorización QR utilizando Gonum
- Autenticación JWT
- Análisis estadístico de matrices
- Validación de matrices diagonales
- Editor dinámico de matrices
- Comunicación entre microservicios
- Variables de entorno
- Contenerización completa

---

# Estructura del Proyecto

```txt
RETO-INTERSEGURO/
│
├── docker-compose.yml
│
├── go-api/
│   ├── main.go
│   ├── Dockerfile
│   ├── go.mod
│   └── .env
│
├── node-api/
│   ├── server.js
│   ├── Dockerfile
│   └── package.json
│
├── frontend/
│   ├── src/
│   ├── package.json
│   └── vite.config.js
```

---

# Variables de Entorno

## API Go

Crear un archivo `.env` dentro de `go-api/`

```env
JWT_SECRET=my_secret_key
NODE_API_URL=http://node-api:3001
```

Para desarrollo local sin Docker:

```env
NODE_API_URL=http://localhost:3001
```

---

# Ejecución del Proyecto con Docker

## Construir y levantar los servicios

```bash
docker compose up --build
```

---

# Servicios

| Servicio | Puerto |
|---|---|
| Frontend | 5173 |
| API Go | 3000 |
| API Node.js | 3001 |

---

# Autenticación

El proyecto implementa autenticación JWT para proteger el endpoint principal encargado de realizar la factorización QR.

## Endpoint Login

```http
POST /login
```

## Body de Ejemplo

```json
{
  "username": "admin",
  "password": "123456"
}
```

## Respuesta

```json
{
  "token": "JWT_TOKEN"
}
```

---

# Endpoint QR

```http
POST /api/qr
```

## Headers

```txt
Authorization: Bearer JWT_TOKEN
Content-Type: application/json
```

## Request de Ejemplo

```json
{
  "matrix": [
    [1, 2],
    [3, 4]
  ]
}
```

---

# Respuesta de Ejemplo

```json
{
  "max": 7.63,
  "min": -129.81,
  "sum": -366.92,
  "average": -20.38,
  "qIsDiagonal": false,
  "rIsDiagonal": false
}
```

---

# Frontend

El frontend desarrollado en Vue permite:

- Configuración dinámica de dimensiones
- Edición manual de matrices
- Plantillas rápidas
- Autenticación JWT
- Cálculo de factorización QR
- Visualización de resultados

---

# Consideraciones Técnicas

- La factorización QR se realiza utilizando la librería Gonum
- La autenticación JWT se implementa mediante middleware de Fiber
- La comunicación entre APIs se realiza mediante peticiones HTTP
- Docker Compose se utiliza para la orquestación local

---

# Autor

Luis Vasquez
