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
  {
    id: 'TODO BUJE',
    nombre: 'Movigom (Todo Buje)',
    descripcion: 'Listas Movigom / Todo Buje por línea (.xlsx)',
    logo: '/img/proveedores/movigom.png',
    acceptedExtensions: ['.xlsx'],
    activo: true,
    sublistas: [
      { id: 'TODO BUJE - BUJES', nombre: 'Bujes' },
      { id: 'TODO BUJE - CHIPI', nombre: 'Chipi' },
      { id: 'TODO BUJE - CRV', nombre: 'CRV' },
      { id: 'TODO BUJE - ELASTICOS', nombre: 'Elásticos' },
      { id: 'TODO BUJE - FEY', nombre: 'Fey' },
      { id: 'TODO BUJE - FUNDICION', nombre: 'Fundición' },
      { id: 'TODO BUJE - PULMONES', nombre: 'Pulmones' },
      { id: 'TODO BUJE - RIVERTEC', nombre: 'Rivertec' },
    ],
  },
  {
    id: 'HP TRUCKS',
    nombre: 'HP Trucks',
    descripcion: 'Lista oficial de precios HP Trucks (.xlsx)',
    logo: '/img/proveedores/hp_trucks.png',
    acceptedExtensions: ['.xlsx'],
    activo: true,
  },
  {
    id: 'BMR',
    nombre: 'BMR',
    descripcion: 'Lista oficial de precios BMR (.xlsx)',
    logo: '/img/proveedores/bmr.png',
    acceptedExtensions: ['.xlsx'],
    activo: true,
  },
];

export function getProveedorByKey(key) {
  if (!key) return null;
  const normalized = String(key).trim().toUpperCase();

  for (const prov of PROVEEDORES) {
    if (prov.id === normalized) {
      return prov;
    }
    if (Array.isArray(prov.sublistas)) {
      const sub = prov.sublistas.find((item) => item.id === normalized);
      if (sub) {
        return {
          ...prov,
          id: sub.id,
          nombre: `Movigom · ${sub.nombre}`,
        };
      }
    }
  }

  return null;
}

export const MAX_FILE_SIZE_MB = 20;
export const MAX_FILE_SIZE_BYTES = MAX_FILE_SIZE_MB * 1024 * 1024;
