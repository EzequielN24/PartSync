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
 * Busca repuestos por código o descripción con paginación y filtro opcional por proveedor en el servidor.
 * GET /v1/repuestos?q={texto}&page={pagina}&limit={limite}&proveedor={proveedor}
 */
export async function buscarRepuestos(query, { page = 1, limit = 50, proveedor = '', signal } = {}) {
  const trimmed = query.trim();
  if (!trimmed) {
    return { items: [], total: 0, page: 1, limit, totalPages: 0 };
  }

  const params = new URLSearchParams({
    q: trimmed,
    page: String(page),
    limit: String(limit),
  });

  if (proveedor && proveedor !== 'TODOS') {
    params.set('proveedor', proveedor);
  }

  const response = await fetch(`${API_BASE_URL}/v1/repuestos?${params.toString()}`, {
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
  if (Array.isArray(data)) {
    return {
      items: data,
      total: data.length,
      page,
      limit,
      totalPages: data.length > 0 ? Math.ceil(data.length / limit) : 0,
    };
  }

  const items = Array.isArray(data?.items) ? data.items : [];
  const total = typeof data?.total === 'number' ? data.total : items.length;
  const currentLimit = typeof data?.limit === 'number' && data.limit > 0 ? data.limit : limit;
  const totalPages =
    typeof data?.totalPages === 'number'
      ? data.totalPages
      : total > 0
        ? Math.ceil(total / currentLimit)
        : 0;

  return {
    items,
    total,
    page: typeof data?.page === 'number' && data.page > 0 ? data.page : page,
    limit: currentLimit,
    totalPages,
  };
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
 * POST /v1/importar
 */
export async function importarLista({ proveedor, file, fechaModificacion }) {
  const formData = new FormData();
  formData.append('proveedor', proveedor);
  formData.append('file', file);
  formData.append('fecha_modificacion', fechaModificacion || formatFechaModificacion(file));

  const response = await fetch(`${API_BASE_URL}/v1/importar`, {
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
