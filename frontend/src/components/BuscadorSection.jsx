import { Fragment, useEffect, useMemo, useRef, useState } from 'react';
import {
  Search,
  X,
  Copy,
  Check,
  AlertCircle,
  ArrowUpDown,
  FileSpreadsheet,
  PackageSearch,
  RefreshCw,
  ChevronLeft,
  ChevronRight,
  ChevronDown,
  Calendar,
  Percent,
  Calculator,
} from 'lucide-react';
import { buscarRepuestos } from '../api/repuestos';
import { PROVEEDORES, getProveedorByKey } from '../config/proveedores';

const PAGE_SIZE = 50;

function getPageNumbers(current, total) {
  if (total <= 7) {
    return Array.from({ length: total }, (_, i) => i + 1);
  }

  const pages = [1];

  if (current > 3) {
    pages.push('ellipsis-left');
  }

  const start = Math.max(2, current - 1);
  const end = Math.min(total - 1, current + 1);

  for (let p = start; p <= end; p++) {
    pages.push(p);
  }

  if (current < total - 2) {
    pages.push('ellipsis-right');
  }

  pages.push(total);
  return pages;
}

const currencyFormatter = new Intl.NumberFormat('es-AR', {
  style: 'currency',
  currency: 'ARS',
  minimumFractionDigits: 2,
  maximumFractionDigits: 2,
});

function formatPrice(value) {
  const numeric = Number(value);
  if (Number.isNaN(numeric)) return '$ 0,00';
  return currencyFormatter.format(numeric);
}

function HighlightText({ text, query }) {
  const cleanQuery = query.trim();
  if (!cleanQuery || !text) return text;

  const escaped = cleanQuery.replace(/[.*+?^${}()|[\]\\]/g, '\\$&');
  const parts = String(text).split(new RegExp(`(${escaped})`, 'gi'));

  return parts.map((part, idx) =>
    part.toLowerCase() === cleanQuery.toLowerCase() ? (
      <mark key={idx} className="highlight-mark">
        {part}
      </mark>
    ) : (
      part
    )
  );
}

export function BuscadorSection({ onGoToImport }) {
  const [query, setQuery] = useState('');
  const [results, setResults] = useState([]);
  const [loading, setLoading] = useState(false);
  const [error, setError] = useState('');
  const [hasSearched, setHasSearched] = useState(false);
  const [selectedProvider, setSelectedProvider] = useState('TODOS');
  const [sortConfig, setSortConfig] = useState({ key: null, direction: 'asc' });
  const [currentPage, setCurrentPage] = useState(1);
  const [totalResults, setTotalResults] = useState(0);
  const [totalPages, setTotalPages] = useState(0);
  const [expandedRowKey, setExpandedRowKey] = useState(null);
  const [markupPercent, setMarkupPercent] = useState('');
  const [includeIva, setIncludeIva] = useState(false);
  const [copiedId, setCopiedId] = useState(null);

  const inputRef = useRef(null);
  const resultsCardRef = useRef(null);
  const abortRef = useRef(null);
  const selectedProviderRef = useRef('TODOS');

  const executeSearch = async (term, page = 1, provider = selectedProviderRef.current) => {
    const trimmed = term.trim();

    if (abortRef.current) {
      abortRef.current.abort();
    }

    if (!trimmed) {
      setResults([]);
      setTotalResults(0);
      setTotalPages(0);
      setError('');
      setLoading(false);
      setHasSearched(false);
      setCurrentPage(1);
      setExpandedRowKey(null);
      return;
    }

    const controller = new AbortController();
    abortRef.current = controller;

    setLoading(true);
    setError('');
    setHasSearched(true);

    try {
      const data = await buscarRepuestos(trimmed, {
        page,
        limit: PAGE_SIZE,
        proveedor: provider,
        signal: controller.signal,
      });
      setResults(data.items);
      setTotalResults(data.total);
      setTotalPages(data.totalPages);
      setCurrentPage(data.page);
      setExpandedRowKey(null);
    } catch (err) {
      if (err.name === 'AbortError') return;
      setResults([]);
      setTotalResults(0);
      setTotalPages(0);
      setError(
        err.message ||
          'No se pudo conectar con el servidor. Verificá que el backend esté corriendo en http://localhost:8080.'
      );
    } finally {
      if (!controller.signal.aborted) {
        setLoading(false);
      }
    }
  };

  useEffect(() => {
    const timer = setTimeout(() => {
      executeSearch(query, 1);
    }, 300);

    return () => clearTimeout(timer);
  }, [query]);

  useEffect(() => {
    return () => {
      if (abortRef.current) abortRef.current.abort();
    };
  }, []);

  const handleSubmit = (e) => {
    e.preventDefault();
    executeSearch(query, 1, selectedProviderRef.current);
  };

  const handleClear = () => {
    setQuery('');
    inputRef.current?.focus();
  };

  const handleCopyCode = async (codigo, id) => {
    try {
      await navigator.clipboard.writeText(String(codigo));
      setCopiedId(id);
      setTimeout(() => {
        setCopiedId((current) => (current === id ? null : current));
      }, 1500);
    } catch {
      // Clipboard API no disponible
    }
  };

  const toggleSort = (key) => {
    setSortConfig((prev) => {
      if (prev.key === key) {
        return { key, direction: prev.direction === 'asc' ? 'desc' : 'asc' };
      }
      return { key, direction: 'asc' };
    });
    setExpandedRowKey(null);
  };

  const handleProviderFilter = (prov) => {
    selectedProviderRef.current = prov;
    setSelectedProvider(prov);
    setExpandedRowKey(null);
    if (query.trim()) {
      executeSearch(query, 1, prov);
    }
  };

  const handlePageChange = (page) => {
    if (page < 1 || page > totalPages || page === currentPage) return;
    executeSearch(query, page, selectedProviderRef.current);
    resultsCardRef.current?.scrollIntoView({ behavior: 'smooth', block: 'start' });
  };

  const toggleRowExpand = (rowKey) => {
    setExpandedRowKey((current) => (current === rowKey ? null : rowKey));
  };

  const availableProviders = useMemo(() => {
    const counts = new Map();
    for (const item of results) {
      const prov = item.listaproveniente || 'SIN PROVEEDOR';
      counts.set(prov, (counts.get(prov) || 0) + 1);
    }
    return Array.from(counts.entries());
  }, [results]);

  const displayedResults = useMemo(() => {
    if (!sortConfig.key) return results;

    return [...results].sort((a, b) => {
      const dir = sortConfig.direction === 'asc' ? 1 : -1;
      if (sortConfig.key === 'precio') {
        return (Number(a.precio) - Number(b.precio)) * dir;
      }
      return String(a[sortConfig.key] || '').localeCompare(String(b[sortConfig.key] || ''), 'es') * dir;
    });
  }, [results, sortConfig]);

  const safePage = Math.min(currentPage, Math.max(1, totalPages));
  const startIndex = (safePage - 1) * PAGE_SIZE;
  const endIndex = startIndex + results.length;
  const paginatedResults = displayedResults;

  const pageNumbers = useMemo(
    () => getPageNumbers(safePage, totalPages),
    [safePage, totalPages]
  );

  return (
    <section aria-labelledby="buscador-heading">
      <div className="section-header">
        <div>
          <h1 id="buscador-heading" className="section-title">
            Buscador de Repuestos
          </h1>
          <p className="section-subtitle">
            Consultá precios y códigos en simultáneo sobre todas las listas de proveedores cargadas.
          </p>
        </div>
      </div>

      <div className="card search-card">
        <form className="search-form" onSubmit={handleSubmit}>
          <div className="search-input-wrap">
            <span className="search-input-icon" aria-hidden="true">
              <Search size={20} />
            </span>
            <input
              ref={inputRef}
              type="text"
              className="search-input"
              placeholder="Buscar por código o descripción (ej: 6000, FALCON, filtro...)"
              value={query}
              onChange={(e) => setQuery(e.target.value)}
              autoFocus
            />
            {query && (
              <button
                type="button"
                className="search-clear-btn"
                onClick={handleClear}
                aria-label="Limpiar búsqueda"
                title="Limpiar búsqueda"
              >
                <X size={16} />
              </button>
            )}
          </div>

          <div className="search-provider-wrap">
            <select
              className="search-provider-select"
              aria-label="Filtrar por lista de precios"
              value={selectedProvider}
              onChange={(e) => handleProviderFilter(e.target.value)}
            >
              <option value="TODOS">Todas las listas</option>
              {PROVEEDORES.filter((p) => p.activo).map((prov) =>
                Array.isArray(prov.sublistas) ? (
                  <optgroup key={prov.id} label={prov.nombre}>
                    <option value={prov.id}>{prov.nombre} — Todas</option>
                    {prov.sublistas.map((sub) => (
                      <option key={sub.id} value={sub.id}>
                        {prov.nombre} · {sub.nombre}
                      </option>
                    ))}
                  </optgroup>
                ) : (
                  <option key={prov.id} value={prov.id}>
                    {prov.nombre}
                  </option>
                )
              )}
            </select>
          </div>

          <button type="submit" className="btn btn-primary" disabled={loading}>
            <Search size={18} />
            <span>Buscar</span>
          </button>
        </form>
      </div>

      {error && (
        <div className="alert alert-error" role="alert" style={{ marginBottom: 20 }}>
          <AlertCircle size={20} style={{ flexShrink: 0, marginTop: 2 }} />
          <div className="alert-body">
            <div className="alert-title">No se pudo realizar la búsqueda</div>
            <div>{error}</div>
          </div>
          <button
            type="button"
            className="btn btn-secondary"
            style={{ padding: '7px 12px', fontSize: '0.84rem' }}
            onClick={() => executeSearch(query, currentPage, selectedProviderRef.current)}
          >
            <RefreshCw size={15} />
            <span>Reintentar</span>
          </button>
        </div>
      )}

      <div className="card" ref={resultsCardRef}>
        {loading && (
          <div className="skeleton-list" aria-busy="true" aria-label="Buscando repuestos">
            <div className="skeleton-row" />
            <div className="skeleton-row" />
            <div className="skeleton-row" />
            <div className="skeleton-row" />
            <div className="skeleton-row" />
          </div>
        )}

        {!loading && !hasSearched && (
          <div className="empty-state">
            <div className="empty-logo-ring">
              <img src="/img/Logo_Lopez_Completo.png" alt="Logo López Repuestos" />
            </div>
            <h3>Empezá escribiendo un código o descripción</h3>
            <p>
              La búsqueda se actualiza automáticamente mientras escribís y compara todas las listas de
              precios importadas.
            </p>
            <button
              type="button"
              className="btn btn-secondary"
              style={{ marginTop: 8 }}
              onClick={onGoToImport}
            >
              <FileSpreadsheet size={17} />
              <span>Cargar o actualizar una lista de precios</span>
            </button>
          </div>
        )}

        {!loading && hasSearched && !error && results.length === 0 && (
          <div className="empty-state">
            <div className="empty-logo-ring">
              <PackageSearch size={36} color="#334eac" />
            </div>
            <h3>
              Sin resultados para &ldquo;{query.trim()}&rdquo;
              {selectedProvider !== 'TODOS' && (
                <> en {getProveedorByKey(selectedProvider)?.nombre || selectedProvider}</>
              )}
            </h3>
            <p>
              No encontramos repuestos que coincidan con ese código o descripción. Probá con otro
              término{selectedProvider !== 'TODOS' ? ', quitá el filtro de lista' : ''} o verificá que
              la lista del proveedor esté cargada.
            </p>
            <div style={{ display: 'flex', gap: 10, flexWrap: 'wrap', justifyContent: 'center' }}>
              {selectedProvider !== 'TODOS' && (
                <button
                  type="button"
                  className="btn btn-primary"
                  onClick={() => handleProviderFilter('TODOS')}
                >
                  Buscar en todas las listas
                </button>
              )}
              <button type="button" className="btn btn-secondary" onClick={handleClear}>
                Limpiar búsqueda
              </button>
            </div>
          </div>
        )}

        {!loading && results.length > 0 && (
          <>
            <div className="results-toolbar">
              <div className="results-count">
                {totalPages > 1 ? (
                  <span>
                    Mostrando{' '}
                    <strong>
                      {startIndex + 1}–{endIndex}
                    </strong>{' '}
                    de <strong>{totalResults.toLocaleString('es-AR')}</strong> repuestos
                  </span>
                ) : (
                  <span>
                    Mostrando <strong>{displayedResults.length.toLocaleString('es-AR')}</strong>{' '}
                    {displayedResults.length === 1 ? 'repuesto' : 'repuestos'}
                  </span>
                )}
                {totalPages > 1 && (
                  <span className="limit-pill">
                    Página {safePage} de {totalPages}
                  </span>
                )}
              </div>

              {(availableProviders.length > 1 || selectedProvider !== 'TODOS') && (
                <div className="provider-filters" role="group" aria-label="Filtrar por proveedor">
                  <button
                    type="button"
                    className={`filter-chip ${selectedProvider === 'TODOS' ? 'active' : ''}`}
                    onClick={() => handleProviderFilter('TODOS')}
                  >
                    Todas las listas{selectedProvider === 'TODOS' ? ` (${results.length})` : ''}
                  </button>
                  {availableProviders.map(([prov, count]) => {
                    const provInfo = getProveedorByKey(prov);
                    const isActive =
                      selectedProvider !== 'TODOS' &&
                      (selectedProvider === prov.toUpperCase() || selectedProvider === prov);
                    return (
                      <button
                        key={prov}
                        type="button"
                        className={`filter-chip ${isActive ? 'active' : ''}`}
                        onClick={() => handleProviderFilter(isActive ? 'TODOS' : prov)}
                      >
                        {provInfo?.logo && (
                          <img
                            src={provInfo.logo}
                            alt=""
                            aria-hidden="true"
                            className="filter-chip-logo"
                          />
                        )}
                        <span>
                          {provInfo?.nombre || prov} ({count})
                        </span>
                      </button>
                    );
                  })}
                </div>
              )}
            </div>

            <div className="table-wrap">
              <table className="parts-table">
                <thead>
                  <tr>
                    <th className="sortable" onClick={() => toggleSort('codigo')}>
                      <span className="th-content">
                        Código <ArrowUpDown size={13} />
                      </span>
                    </th>
                    <th className="sortable" onClick={() => toggleSort('descripcion')}>
                      <span className="th-content">
                        Descripción <ArrowUpDown size={13} />
                      </span>
                    </th>
                    <th>Proveedor</th>
                    <th className="sortable th-right" onClick={() => toggleSort('precio')}>
                      <span className="th-content">
                        Precio <ArrowUpDown size={13} />
                      </span>
                    </th>
                  </tr>
                </thead>
                <tbody>
                  {paginatedResults.map((item, idx) => {
                    const rowKey = item.ID ?? `${item.listaproveniente}-${item.codigo}-${startIndex + idx}`;
                    const isCopied = copiedId === rowKey;
                    const isExpanded = expandedRowKey === rowKey;
                    const provInfo = getProveedorByKey(item.listaproveniente);

                    return (
                      <Fragment key={rowKey}>
                        <tr
                          className={`part-row ${isExpanded ? 'is-expanded' : ''}`}
                          onClick={() => toggleRowExpand(rowKey)}
                          aria-expanded={isExpanded}
                        >
                          <td className="code-cell">
                            <div className="code-wrapper">
                              <span
                                className={`row-chevron ${isExpanded ? 'rotated' : ''}`}
                                aria-hidden="true"
                              >
                                <ChevronDown size={16} />
                              </span>
                              <span className="part-code">
                                <HighlightText text={item.codigo} query={query} />
                              </span>
                              <button
                                type="button"
                                className={`copy-btn ${isCopied ? 'copied' : ''}`}
                                onClick={(e) => {
                                  e.stopPropagation();
                                  handleCopyCode(item.codigo, rowKey);
                                }}
                                title={isCopied ? 'Código copiado' : 'Copiar código'}
                                aria-label={`Copiar código ${item.codigo}`}
                              >
                                {isCopied ? <Check size={14} /> : <Copy size={14} />}
                              </button>
                            </div>
                          </td>
                          <td className="desc-cell">
                            <HighlightText text={item.descripcion} query={query} />
                          </td>
                          <td>
                            <span className="provider-badge">
                              {provInfo?.logo && (
                                <img
                                  src={provInfo.logo}
                                  alt={`Logo ${provInfo.nombre}`}
                                  className="provider-badge-logo"
                                />
                              )}
                              <span>{provInfo?.nombre || item.listaproveniente}</span>
                            </span>
                          </td>
                          <td className="price-cell">{formatPrice(item.precio)}</td>
                        </tr>

                        {isExpanded && (() => {
                          const basePrice = Number(item.precio) || 0;
                          const parsedPercent = Number(String(markupPercent).replace(',', '.'));
                          const safePercent = Number.isFinite(parsedPercent) ? parsedPercent : 0;
                          const priceWithMarkup = basePrice * (1 + safePercent / 100);
                          const finalPrice = includeIva ? priceWithMarkup * 1.21 : priceWithMarkup;

                          return (
                            <tr className="part-detail-row">
                              <td colSpan={4}>
                                <div className="part-detail-panel">
                                  <div className="part-detail-item">
                                    <span className="part-detail-icon" aria-hidden="true">
                                      <Calendar size={16} />
                                    </span>
                                    <div className="part-detail-text">
                                      <span className="part-detail-label">
                                        Última modificación de la lista
                                      </span>
                                      <span className="part-detail-value">
                                        {item.fecha_modificacion && item.fecha_modificacion.trim()
                                          ? item.fecha_modificacion
                                          : 'Sin fecha registrada'}
                                      </span>
                                    </div>
                                  </div>

                                  <span className="part-detail-divider" aria-hidden="true" />

                                  <div className="price-calc-group">
                                    <label className="calc-field">
                                      <span className="part-detail-label">Sumar porcentaje</span>
                                      <div className="calc-input-wrap">
                                        <input
                                          type="number"
                                          step="any"
                                          inputMode="decimal"
                                          className="calc-percent-input"
                                          placeholder="0"
                                          value={markupPercent}
                                          onChange={(e) => setMarkupPercent(e.target.value)}
                                        />
                                        <span className="calc-percent-suffix" aria-hidden="true">
                                          <Percent size={13} />
                                        </span>
                                      </div>
                                    </label>

                                    <label className="calc-iva-toggle">
                                      <input
                                        type="checkbox"
                                        checked={includeIva}
                                        onChange={(e) => setIncludeIva(e.target.checked)}
                                      />
                                      <span className="calc-iva-label">Incluir IVA (+21%)</span>
                                    </label>
                                  </div>

                                  <div className="calc-result-box">
                                    <span className="part-detail-icon" aria-hidden="true">
                                      <Calculator size={16} />
                                    </span>
                                    <div className="part-detail-text">
                                      <span className="part-detail-label">
                                        Precio final
                                        {safePercent !== 0 ? ` (+${safePercent}%)` : ''}
                                        {includeIva ? ' + IVA 21%' : ''}
                                      </span>
                                      <span className="calc-final-price">
                                        {formatPrice(finalPrice)}
                                      </span>
                                      {includeIva && (
                                        <span className="calc-subtotal-hint">
                                          Subtotal sin IVA: {formatPrice(priceWithMarkup)}
                                        </span>
                                      )}
                                    </div>
                                  </div>
                                </div>
                              </td>
                            </tr>
                          );
                        })()}
                      </Fragment>
                    );
                  })}
                </tbody>
              </table>
            </div>

            {totalPages > 1 && (
              <nav className="pagination-bar" aria-label="Paginación de resultados">
                <span className="pagination-info">
                  Mostrando <strong>{startIndex + 1}–{endIndex}</strong> de{' '}
                  <strong>{totalResults.toLocaleString('es-AR')}</strong> artículos
                </span>

                <div className="pagination-controls">
                  <button
                    type="button"
                    className="page-btn page-btn-nav"
                    disabled={safePage === 1}
                    onClick={() => handlePageChange(safePage - 1)}
                    aria-label="Página anterior"
                  >
                    <ChevronLeft size={16} />
                    <span>Anterior</span>
                  </button>

                  {pageNumbers.map((entry) =>
                    typeof entry === 'string' ? (
                      <span key={entry} className="page-ellipsis" aria-hidden="true">
                        …
                      </span>
                    ) : (
                      <button
                        key={entry}
                        type="button"
                        className={`page-btn ${entry === safePage ? 'active' : ''}`}
                        onClick={() => handlePageChange(entry)}
                        aria-current={entry === safePage ? 'page' : undefined}
                      >
                        {entry}
                      </button>
                    )
                  )}

                  <button
                    type="button"
                    className="page-btn page-btn-nav"
                    disabled={safePage === totalPages}
                    onClick={() => handlePageChange(safePage + 1)}
                    aria-label="Página siguiente"
                  >
                    <span>Siguiente</span>
                    <ChevronRight size={16} />
                  </button>
                </div>
              </nav>
            )}
          </>
        )}
      </div>
    </section>
  );
}
