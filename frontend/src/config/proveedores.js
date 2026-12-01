export const PROVEEDORES = [
  {
    id: 'EMSF',
    nombre: 'EMSF',
    descripcion: 'Lista oficial de precios EMSF (.xlsx / .pdf)',
    logo: '/img/proveedores/EMSF.jfif',
    acceptedExtensions: ['.xlsx', '.pdf'],
    activo: true,
  },
  {
    id: 'JUNTAS PAMPA',
    nombre: 'Juntas Pampa',
    descripcion: 'Lista oficial de precios Juntas Pampa (.xlsx)',
    logo: '/img/proveedores/Juntas_Pampa.png',
    acceptedExtensions: ['.xlsx'],
    activo: true,
  },
  {
    id: 'DISTRIBUIDORA VIP',
    nombre: 'Distribuidora Vip',
    descripcion: 'Lista oficial de precios Distribuidora Vip (.xlsx)',
    logo: '/img/proveedores/Distribuidora_Vip.svg',
    acceptedExtensions: ['.xlsx'],
    activo: true,
  },
  {
    id: 'RIVALTA',
    nombre: 'Rivalta',
    descripcion: 'Lista oficial de precios Rivalta (.xlsx)',
    logo: '/img/proveedores/rivalta.png',
    acceptedExtensions: ['.xlsx'],
    activo: true,
  },
  {
    id: 'PESARO',
    nombre: 'Pesaro',
    descripcion: 'Lista oficial de precios Pesaro (.xlsx)',
    logo: '/img/proveedores/pesaro.png',
    acceptedExtensions: ['.xlsx'],
    activo: true,
  },
  {
    id: 'RG FRENOS',
    nombre: 'RG Frenos',
    descripcion: 'Lista oficial de precios RG Frenos (.xlsx)',
    logo: '/img/proveedores/rgfrenos.png',
    acceptedExtensions: ['.xlsx'],
    activo: true,
  },
  {
    id: 'SP',
    nombre: 'SP',
    descripcion: 'Lista oficial de precios SP (.xlsx)',
    logo: '/img/proveedores/sp.png',
    acceptedExtensions: ['.xlsx'],
    activo: true,
  },
  {
    id: 'KORPER',
    nombre: 'Korper',
    descripcion: 'Lista oficial de precios Korper (.xlsx)',
    logo: '/img/proveedores/korper.png',
    acceptedExtensions: ['.xlsx'],
    activo: true,
  },
  {
    id: 'MERCOSIL',
    nombre: 'Mercosil',
    descripcion: 'Lista oficial de precios Mercosil (.xlsx)',
    logo: '/img/proveedores/mercosil.png',
    acceptedExtensions: ['.xlsx'],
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
