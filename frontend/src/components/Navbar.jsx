import { Search, FileSpreadsheet } from 'lucide-react';

export function Navbar({ activeTab, onTabChange }) {
  return (
    <header className="navbar">
      <div className="navbar-inner">
        <div className="navbar-brand">
          <img
            src="/img/Logo_Lopez_Completo_blanco.png"
            alt="López Repuestos SRL"
            className="navbar-logo-full"
          />
          <img
            src="/img/Loco_Lopez_blanco.png"
            alt="López Repuestos SRL"
            className="navbar-logo-compact"
          />
          <span className="navbar-divider" aria-hidden="true" />
          <div className="navbar-app-info">
            <span className="navbar-app-name">PartSync</span>
            <span className="navbar-app-subtitle">Listas de Precios Unificadas</span>
          </div>
        </div>

        <nav className="navbar-tabs" aria-label="Secciones principales">
          <button
            type="button"
            className={`nav-tab ${activeTab === 'buscar' ? 'active' : ''}`}
            onClick={() => onTabChange('buscar')}
            aria-current={activeTab === 'buscar' ? 'page' : undefined}
          >
            <Search size={17} />
            <span>Buscar Repuestos</span>
          </button>
          <button
            type="button"
            className={`nav-tab ${activeTab === 'importar' ? 'active' : ''}`}
            onClick={() => onTabChange('importar')}
            aria-current={activeTab === 'importar' ? 'page' : undefined}
          >
            <FileSpreadsheet size={17} />
            <span>Cargar Listas</span>
          </button>
        </nav>
      </div>
    </header>
  );
}
