import { useRef, useState } from 'react';
import {
  Upload,
  FileSpreadsheet,
  CheckCircle2,
  AlertCircle,
  Info,
  Trash2,
  Loader2,
  Clock,
  ArrowRight,
  Check,
  PlusCircle,
} from 'lucide-react';
import { formatFechaModificacion, importarLista } from '../api/repuestos';
import {
  MAX_FILE_SIZE_BYTES,
  MAX_FILE_SIZE_MB,
  PROVEEDORES,
  getProveedorByKey,
} from '../config/proveedores';

const HISTORY_STORAGE_KEY = 'partsync_import_history';

function loadHistory() {
  try {
    const raw = localStorage.getItem(HISTORY_STORAGE_KEY);
    const parsed = raw ? JSON.parse(raw) : [];
    return Array.isArray(parsed) ? parsed : [];
  } catch {
    return [];
  }
}

function saveHistory(items) {
  try {
    localStorage.setItem(HISTORY_STORAGE_KEY, JSON.stringify(items.slice(0, 10)));
  } catch {
    // Ignorar errores de almacenamiento
  }
}

function formatFileSize(bytes) {
  if (bytes < 1024) return `${bytes} B`;
  if (bytes < 1024 * 1024) return `${(bytes / 1024).toFixed(1)} KB`;
  return `${(bytes / (1024 * 1024)).toFixed(2)} MB`;
}

function formatDateTime(isoString) {
  try {
    return new Intl.DateTimeFormat('es-AR', {
      day: '2-digit',
      month: '2-digit',
      year: 'numeric',
      hour: '2-digit',
      minute: '2-digit',
    }).format(new Date(isoString));
  } catch {
    return isoString;
  }
}

export function ImportarSection({ onGoToSearch }) {
  const [selectedProviderId, setSelectedProviderId] = useState(PROVEEDORES[0]?.id || 'EMSF');
  const [customProvider, setCustomProvider] = useState('');
  const [file, setFile] = useState(null);
  const [isDragging, setIsDragging] = useState(false);
  const [loading, setLoading] = useState(false);
  const [error, setError] = useState('');
  const [result, setResult] = useState(null);
  const [history, setHistory] = useState(() => loadHistory());

  const fileInputRef = useRef(null);

  const effectiveProvider =
    selectedProviderId === '__CUSTOM__' ? customProvider.trim().toUpperCase() : selectedProviderId;

  const validateAndSetFile = (candidate) => {
    setError('');
    setResult(null);

    if (!candidate) return;

    const lowerName = candidate.name.toLowerCase();
    if (!lowerName.endsWith('.xlsx')) {
      setError('El archivo debe tener formato Excel (.xlsx).');
      return;
    }

    if (candidate.size > MAX_FILE_SIZE_BYTES) {
      setError(`El archivo supera el límite máximo permitido de ${MAX_FILE_SIZE_MB} MB.`);
      return;
    }

    setFile(candidate);
  };

  const handleFileChange = (e) => {
    const selected = e.target.files?.[0];
    validateAndSetFile(selected);
  };

  const handleDrop = (e) => {
    e.preventDefault();
    setIsDragging(false);
    const dropped = e.dataTransfer.files?.[0];
    validateAndSetFile(dropped);
  };

  const handleClearFile = (e) => {
    e.stopPropagation();
    setFile(null);
    setError('');
    if (fileInputRef.current) {
      fileInputRef.current.value = '';
    }
  };

  const handleSubmit = async (e) => {
    e.preventDefault();
    setError('');
    setResult(null);

    if (!effectiveProvider) {
      setError('Seleccioná o ingresá un proveedor válido.');
      return;
    }

    if (!file) {
      setError('Seleccioná un archivo .xlsx antes de importar.');
      return;
    }

    setLoading(true);
    try {
      const fechaModificacion = formatFechaModificacion(file);
      const response = await importarLista({
        proveedor: effectiveProvider,
        file,
        fechaModificacion,
      });

      setResult(response);

      const newEntry = {
        id: Date.now(),
        proveedor: response.proveedor || effectiveProvider,
        cantidad: response.cantidad ?? 0,
        fileName: file.name,
        importedAt: new Date().toISOString(),
      };

      const nextHistory = [newEntry, ...history].slice(0, 10);
      setHistory(nextHistory);
      saveHistory(nextHistory);

      setFile(null);
      if (fileInputRef.current) {
        fileInputRef.current.value = '';
      }
    } catch (err) {
      setError(err.message || 'No se pudo importar la lista de precios.');
    } finally {
      setLoading(false);
    }
  };

  return (
    <section aria-labelledby="importar-heading">
      <div className="section-header">
        <div>
          <h1 id="importar-heading" className="section-title">
            Cargar Listas de Precios
          </h1>
          <p className="section-subtitle">
            Subí el archivo Excel (.xlsx) correspondiente a cada proveedor para actualizar el catálogo.
          </p>
        </div>
      </div>

      <div className="import-grid">
        <div className="card import-card">
          <form onSubmit={handleSubmit}>
            <div className="form-group">
              <label className="form-label">1. Seleccioná el proveedor</label>
              <div className="provider-cards">
                {PROVEEDORES.map((prov) => {
                  const isSelected = selectedProviderId === prov.id;
                  return (
                    <button
                      key={prov.id}
                      type="button"
                      className={`provider-option ${isSelected ? 'selected' : ''}`}
                      onClick={() => {
                        setSelectedProviderId(prov.id);
                        setError('');
                      }}
                    >
                      <div className="provider-option-header">
                        <div className="provider-logo-box">
                          <img
                            src={prov.logo}
                            alt={`Logo ${prov.nombre}`}
                            className="provider-logo-img"
                          />
                        </div>
                        {isSelected && (
                          <span className="provider-selected-check" aria-hidden="true">
                            <Check size={14} />
                          </span>
                        )}
                      </div>
                      <span className="provider-option-name">{prov.nombre}</span>
                      <span className="provider-option-desc">{prov.descripcion}</span>
                    </button>
                  );
                })}

                <button
                  type="button"
                  className={`provider-option ${selectedProviderId === '__CUSTOM__' ? 'selected' : ''}`}
                  onClick={() => {
                    setSelectedProviderId('__CUSTOM__');
                    setError('');
                  }}
                >
                  <div className="provider-option-header">
                    <div className="provider-logo-box provider-logo-box--icon">
                      <PlusCircle size={22} color="#334eac" />
                    </div>
                    {selectedProviderId === '__CUSTOM__' && (
                      <span className="provider-selected-check" aria-hidden="true">
                        <Check size={14} />
                      </span>
                    )}
                  </div>
                  <span className="provider-option-name">Otro proveedor</span>
                  <span className="provider-option-desc">
                    Ingresar nombre manual si ya está habilitado en el backend
                  </span>
                </button>
              </div>

              {selectedProviderId === '__CUSTOM__' && (
                <input
                  type="text"
                  className="custom-provider-input"
                  placeholder="Ej: EMSF, DISTRIBUIDORA_X..."
                  value={customProvider}
                  onChange={(e) => setCustomProvider(e.target.value)}
                />
              )}
            </div>

            <div className="form-group">
              <label className="form-label">2. Adjuntá el archivo Excel (.xlsx)</label>
              <input
                ref={fileInputRef}
                type="file"
                accept=".xlsx,application/vnd.openxmlformats-officedocument.spreadsheetml.sheet"
                onChange={handleFileChange}
                hidden
              />

              <div
                className={`dropzone ${isDragging ? 'dragging' : ''} ${file ? 'has-file' : ''}`}
                role="button"
                tabIndex={0}
                onClick={() => fileInputRef.current?.click()}
                onKeyDown={(e) => {
                  if (e.key === 'Enter' || e.key === ' ') {
                    e.preventDefault();
                    fileInputRef.current?.click();
                  }
                }}
                onDragOver={(e) => {
                  e.preventDefault();
                  setIsDragging(true);
                }}
                onDragLeave={() => setIsDragging(false)}
                onDrop={handleDrop}
              >
                <div className="dropzone-icon">
                  {file ? <FileSpreadsheet size={26} /> : <Upload size={24} />}
                </div>

                {!file ? (
                  <>
                    <p className="dropzone-title">
                      Hacé clic para seleccionar o arrastrá tu archivo aquí
                    </p>
                    <p className="dropzone-hint">
                      Solo archivos <strong>.xlsx</strong> — tamaño máximo {MAX_FILE_SIZE_MB} MB
                    </p>
                  </>
                ) : (
                  <div className="selected-file-pill">
                    <FileSpreadsheet size={20} color="#334eac" style={{ flexShrink: 0 }} />
                    <div className="selected-file-meta">
                      <div className="selected-file-name" title={file.name}>
                        {file.name}
                      </div>
                      <div className="selected-file-size">
                        {formatFileSize(file.size)} · Última modificación:{' '}
                        {formatFechaModificacion(file)}
                      </div>
                    </div>
                    <button
                      type="button"
                      className="btn-ghost"
                      onClick={handleClearFile}
                      title="Quitar archivo"
                      aria-label="Quitar archivo"
                    >
                      <Trash2 size={16} />
                    </button>
                  </div>
                )}
              </div>
            </div>

            <div className="alert alert-info" style={{ marginBottom: 18 }}>
              <Info size={18} style={{ flexShrink: 0, marginTop: 2 }} />
              <div className="alert-body">
                Al importar, se <strong>reemplazarán todos los repuestos anteriores</strong>{' '}
                pertenecientes a <strong>{effectiveProvider || 'ese proveedor'}</strong> manteniendo
                intactas las listas de otros proveedores.
              </div>
            </div>

            {error && (
              <div className="alert alert-error" role="alert" style={{ marginBottom: 18 }}>
                <AlertCircle size={19} style={{ flexShrink: 0, marginTop: 2 }} />
                <div className="alert-body">
                  <div className="alert-title">Error en la importación</div>
                  <div>{error}</div>
                </div>
              </div>
            )}

            {result && (
              <div className="alert alert-success" role="status" style={{ marginBottom: 18 }}>
                <CheckCircle2 size={20} style={{ flexShrink: 0, marginTop: 2 }} />
                <div className="alert-body">
                  <div className="alert-title">
                    {result.mensaje || 'Lista importada correctamente'}
                  </div>
                  <div>
                    Proveedor <strong>{result.proveedor}</strong>:{' '}
                    <strong>{Number(result.cantidad || 0).toLocaleString('es-AR')}</strong> repuestos
                    actualizados en la base de datos.
                  </div>
                  <div style={{ marginTop: 10 }}>
                    <button
                      type="button"
                      className="btn btn-primary"
                      style={{ padding: '8px 14px', fontSize: '0.86rem' }}
                      onClick={onGoToSearch}
                    >
                      <span>Ir a buscar repuestos</span>
                      <ArrowRight size={15} />
                    </button>
                  </div>
                </div>
              </div>
            )}

            <div className="import-actions">
              <span style={{ fontSize: '0.84rem', color: 'var(--text-muted)' }}>
                Proveedor seleccionado: <strong>{effectiveProvider || '—'}</strong>
              </span>

              <button
                type="submit"
                className="btn btn-primary"
                disabled={loading || !file || !effectiveProvider}
              >
                {loading ? (
                  <>
                    <Loader2 size={18} className="spin" />
                    <span>Importando lista...</span>
                  </>
                ) : (
                  <>
                    <Upload size={18} />
                    <span>Importar lista de precios</span>
                  </>
                )}
              </button>
            </div>
          </form>
        </div>

        <aside className="card history-card" aria-label="Últimas importaciones">
          <div className="history-header">
            <h2 className="history-title">
              <Clock size={18} color="#334eac" />
              <span>Últimas cargas</span>
            </h2>
            {history.length > 0 && (
              <button
                type="button"
                className="btn-ghost"
                style={{ fontSize: '0.78rem', padding: '4px 8px' }}
                onClick={() => {
                  setHistory([]);
                  saveHistory([]);
                }}
              >
                Limpiar
              </button>
            )}
          </div>

          {history.length === 0 ? (
            <div className="history-empty">
              Todavía no registraste cargas desde este navegador. Cuando importes una lista aparecerá
              aquí el resumen.
            </div>
          ) : (
            <div className="history-list">
              {history.map((item) => {
                const provInfo = getProveedorByKey(item.proveedor);
                return (
                  <div key={item.id} className="history-item">
                    <div className="history-item-top">
                      <span className="provider-badge">
                        {provInfo?.logo && (
                          <img
                            src={provInfo.logo}
                            alt=""
                            aria-hidden="true"
                            className="provider-badge-logo"
                          />
                        )}
                        <span>{provInfo?.nombre || item.proveedor}</span>
                      </span>
                      <span className="history-count">
                        {Number(item.cantidad).toLocaleString('es-AR')} ítems
                      </span>
                    </div>
                    <div className="history-file" title={item.fileName}>
                      {item.fileName}
                    </div>
                    <div className="history-date">{formatDateTime(item.importedAt)}</div>
                  </div>
                );
              })}
            </div>
          )}
        </aside>
      </div>
    </section>
  );
}
