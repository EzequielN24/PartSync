export const PROVEEDORES = [
  {
    id: 'EMSF',
    nombre: 'EMSF',
    descripcion: 'Lista oficial de precios EMSF (.xlsx)',
    logo: '/img/proveedores/EMSF.jfif',
    activo: true,
  },
  {
    id: 'JUNTAS PAMPA',
    nombre: 'Juntas Pampa',
    descripcion: 'Lista oficial de precios Juntas Pampa (.xlsx)',
    logo: '/img/proveedores/Juntas_Pampa.png',
    activo: true,
  },
  {
    id: 'DISTRIBUIDORA VIP',
    nombre: 'Distribuidora Vip',
    descripcion: 'Lista oficial de precios Distribuidora Vip (.xlsx)',
    logo: '/img/proveedores/Distribuidora_Vip.svg',
    activo: true,
  },
  {
    id: 'RIVALTA',
    nombre: 'Rivalta',
    descripcion: 'Lista oficial de precios Rivalta (.xlsx)',
    logo: '/img/proveedores/rivalta.png',
    activo: true,
  },
  {
    id: 'PESARO',
    nombre: 'Pesaro',
    descripcion: 'Lista oficial de precios Pesaro (.xlsx)',
    logo: '/img/proveedores/pesaro.png',
    activo: true,
  },
];

export function getProveedorByKey(key) {
  if (!key) return null;
  const normalized = String(key).trim().toUpperCase();
  return PROVEEDORES.find((prov) => prov.id === normalized) || null;
}

export const MAX_FILE_SIZE_MB = 20;
export const MAX_FILE_SIZE_BYTES = MAX_FILE_SIZE_MB * 1024 * 1024;
