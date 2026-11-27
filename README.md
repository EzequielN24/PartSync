# PartSync

Sistema para unificar múltiples listas de precios de repuestos en Excel (cada proveedor con su propio formato) en un único buscador web.

## Stack tecnológico
- **Backend:** Go (`net/http`), GORM, MySQL, `excelize/v2`
- **Frontend:** React + Vite

## Estructura del proyecto
- `backend/cmd/api/` — Punto de entrada del servidor HTTP y embed del frontend.
- `backend/internal/models/` — Modelos de base de datos (`Repuesto`).
- `backend/internal/repository/` — Capa de acceso a datos con GORM.
- `backend/internal/excel/` — Parsers independientes por proveedor.
- `backend/internal/service/` — Lógica de negocio (búsqueda e importación).
- `backend/internal/handler/` — Endpoints HTTP REST (`/api/repuestos`, `/api/importar`).
- `frontend/` — Interfaz web en React.

## Configuración
1. Crear una base de datos `partsync` en MySQL.
2. Copiar `backend/config.example.json` a `backend/config.json` y completar el `dsn` con tu usuario y contraseña de MySQL.

## Ejecución en desarrollo
- **Backend:**
  ```powershell
  cd backend
  go run ./cmd/api
  ```
- **Frontend:**
  ```powershell
  cd frontend
  npm install
  npm run dev
  ```

## Compilar ejecutable único (`partsync.exe`)
```powershell
cd frontend
npm run build -- --outDir ../backend/cmd/api/dist

cd ../backend
go build -o partsync.exe ./cmd/api
```
Para ejecutarlo, colocá `partsync.exe` y `config.json` en la misma carpeta y abrí `http://localhost:8080`.
