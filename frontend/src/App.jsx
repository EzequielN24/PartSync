import { useState } from 'react';
import { Navbar } from './components/Navbar';
import { BuscadorSection } from './components/BuscadorSection';
import { ImportarSection } from './components/ImportarSection';

export default function App() {
  const [activeTab, setActiveTab] = useState('buscar');

  return (
    <div className="app-shell">
      <Navbar activeTab={activeTab} onTabChange={setActiveTab} />

      <main className="app-main">
        {activeTab === 'buscar' ? (
          <BuscadorSection onGoToImport={() => setActiveTab('importar')} />
        ) : (
          <ImportarSection onGoToSearch={() => setActiveTab('buscar')} />
        )}
      </main>

      <footer className="app-footer">
        <div className="footer-inner">
          <span className="footer-brand">
            <img src="/img/Logo_Lopez_Completo.png" alt="" aria-hidden="true" />
            <span>López Repuestos SRL — PartSync</span>
          </span>
          <span>Sistema interno de consulta y actualización de listas de precios</span>
        </div>
      </footer>
    </div>
  );
}
