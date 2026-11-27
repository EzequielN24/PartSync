const API_BASE_URL = (import.meta.env.VITE_API_URL || 'http://localhost:8080').replace(/\/$/, '');

async function parseErrorMessage(response, fallback) {
  try {
    const data = await response.json();
    if (data && typeof data.error === 'string' && data.error.trim()) {
      return data.error;
    }
  } catch {
    // La respuesta no es JSON válido
  }
  return fallback;
}

/**
 * Busca repuestos por código o descripción.
 * GET /api/repuestos?q={texto}
 */
export async function buscarRepuestos(query, { signal } = {}) {
  const trimmed = query.trim();
  if (!trimmed) {
    return [];
  }

  const params = new URLSearchParams({ q: trimmed });
  const response = await fetch(`${API_BASE_URL}/api/repuestos?${params.toString()}`, {
    method: 'GET',
    signal,
  });

  if (!response.ok) {
    const message = await parseErrorMessage(
      response,
      `Error al buscar repuestos (HTTP ${response.status})`
    );
    throw new Error(message);
  }

  const data = await response.json();
  return Array.isArray(data) ? data : [];
}

/**
 * Formatea la fecha de última modificación de un File en formato dd-mm-aaaa.
 */
export function formatFechaModificacion(file) {
  const timestamp = typeof file?.lastModified === 'number' ? file.lastModified : Date.now();
  const date = new Date(timestamp);
  const dd = String(date.getDate()).padStart(2, '0');
  const mm = String(date.getMonth() + 1).padStart(2, '0');
  const yyyy = date.getFullYear();
  return `${dd}-${mm}-${yyyy}`;
}

/**
 * Importa una lista de precios en formato .xlsx para un proveedor.
 * POST /api/importar
 */
export async function importarLista({ proveedor, file, fechaModificacion }) {
  const formData = new FormData();
  formData.append('proveedor', proveedor);
  formData.append('file', file);
  formData.append('fecha_modificacion', fechaModificacion || formatFechaModificacion(file));

  const response = await fetch(`${API_BASE_URL}/api/importar`, {
    method: 'POST',
    body: formData,
  });

  if (!response.ok) {
    const message = await parseErrorMessage(
      response,
      `Error al importar la lista (HTTP ${response.status})`
    );
    throw new Error(message);
  }

  return response.json();
}
