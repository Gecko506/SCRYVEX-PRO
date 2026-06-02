import React, { useState, useEffect } from 'react'
import './App.css'
import './Modal.css'
import './Views.css'
import './Player.css'
import './CameraCard.css'

function App() {
  const apiBase = '/api'
  const cameraId = (cam: any) => cam.id ?? cam.ID
  const deletedAt = (cam: any) => cam.deleted_at ?? cam.DeletedAt
  const [status, setStatus] = useState<any>(null)
  const [systemInfo, setSystemInfo] = useState({ cpu: 0, memory: 0 })
  const [showAddModal, setShowAddModal] = useState(false)
  const [cameras, setCameras] = useState<any[]>([])
  const [deletedCameras, setDeletedCameras] = useState<any[]>([])
  const emptyCam = {
    name: '',
    type: 'rtsp',
    url: '',
    host: '',
    username: '',
    password: '',
    device_id: '',
    refresh_token: '',
    project_id: '',
    client_id: '',
    client_secret: '',
    bridge_host: '',
    stream_name: '',
    command: ''
  }
  const [newCam, setNewCam] = useState(emptyCam)
  const [currentView, setCurrentView] = useState('dashboard')
  const [selectedCam, setSelectedCam] = useState<any>(null)
  const [showTrash, setShowTrash] = useState(false)

  const fetchCameras = () => {
    fetch(`${apiBase}/cameras`)
      .then(res => res.json())
      .then(data => setCameras(data || []))
      .catch(err => console.error(err))
  }

  const fetchDeletedCameras = () => {
    fetch(`${apiBase}/cameras/deleted`)
      .then(res => res.json())
      .then(data => setDeletedCameras(data || []))
      .catch(err => console.error(err))
  }

  useEffect(() => {
    const fetchData = async () => {
      try {
        const sRes = await fetch(`${apiBase}/status`)
        const sData = await sRes.json()
        setStatus(sData)
      } catch (e) { setStatus(null) }

      try {
        const sysRes = await fetch(`${apiBase}/system`)
        const sysData = await sysRes.json()
        setSystemInfo(sysData)
      } catch (e) { console.error(e) }

      fetchCameras()
    }

    fetchData()
    const interval = setInterval(fetchData, 3000)
    return () => clearInterval(interval)
  }, [])

  // Construir URL final con credenciales sin duplicarlas
  const buildFinalUrl = (rawUrl: string, username: string, password: string): string => {
    if (!username || !password) return rawUrl
    try {
      const parsed = new URL(rawUrl)
      // Si ya tiene credenciales en la URL no las duplicar
      if (parsed.username || parsed.password) return rawUrl
      parsed.username = encodeURIComponent(username)
      parsed.password = encodeURIComponent(password)
      return parsed.toString()
    } catch {
      // URL no estándar — insertar manualmente solo si no tiene credenciales
      if (rawUrl.includes('@')) return rawUrl
      if (rawUrl.includes('://')) {
        const [scheme, rest] = rawUrl.split('://')
        return `${scheme}://${encodeURIComponent(username)}:${encodeURIComponent(password)}@${rest}`
      }
      return rawUrl
    }
  }

  const redactSource = (value = ''): string => {
    if (value.toLowerCase().startsWith('ring:')) {
      if (value.includes('?')) {
        return value.replace(/(refresh_token=)[^&\s]+/gi, '$1***')
      }
      return 'ring:***'
    }
    return value
      .replace(/\/\/([^:/@]+):([^@]+)@/g, '//***:***@')
      .replace(/(refresh_token=)[^&\s]+/gi, '$1***')
      .replace(/(client_secret=)[^&\s]+/gi, '$1***')
  }

  const buildCameraPayload = () => {
    const authData: Record<string, string> = {}
    const setAuth = (key: string, value: string) => {
      if (value.trim()) authData[key] = value.trim()
    }

    let url = newCam.url.trim()
    const type = newCam.type

    if (type === 'rtsp' || type === 'http') {
      url = buildFinalUrl(url, newCam.username, newCam.password)
    }
    if (type === 'onvif') {
      url = newCam.url.trim() || newCam.host.trim()
      setAuth('host', newCam.host)
      setAuth('username', newCam.username)
      setAuth('password', newCam.password)
    }
    if (type === 'ring') {
      url = newCam.url.trim() || `ring:?device_id=${encodeURIComponent(newCam.device_id)}&camera_id=${encodeURIComponent(newCam.device_id)}`
      setAuth('device_id', newCam.device_id)
      setAuth('refresh_token', newCam.refresh_token)
    }
    if (type === 'nest') {
      url = newCam.url.trim() || 'nest:?'
      setAuth('project_id', newCam.project_id)
      setAuth('device_id', newCam.device_id)
      setAuth('client_id', newCam.client_id)
      setAuth('client_secret', newCam.client_secret)
      setAuth('refresh_token', newCam.refresh_token)
    }
    if (type === 'wyze') {
      url = newCam.url.trim()
      setAuth('bridge_host', newCam.bridge_host)
      setAuth('stream_name', newCam.stream_name)
      setAuth('username', newCam.username)
      setAuth('password', newCam.password)
    }
    if (type === 'vicohome') {
      url = newCam.url.trim() || 'exec:'
      setAuth('command', newCam.command)
    }

    return {
      name: newCam.name,
      type,
      url,
      has_auth: Object.keys(authData).length > 0 || url.includes('@') || ['ring', 'nest', 'wyze', 'vicohome'].includes(type),
      auth_data: authData
    }
  }

  const handleAddCamera = async (e: React.FormEvent) => {
    e.preventDefault()
    try {
      const payload = buildCameraPayload()

      const res = await fetch(`${apiBase}/cameras`, {
        method: 'POST',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify(payload)
      })
      // go2rtc ahora lo registra el backend — no duplicar aquí

      if (res.ok) {
        setShowAddModal(false)
        setNewCam(emptyCam)
        fetchCameras()
      }
    } catch (err) {
      alert('Error saving camera.')
    }
  }

  const handleDeleteCamera = async (id: number, name: string) => {
    if (!id) {
      alert('No se pudo obtener el ID de la cámara.')
      return
    }
    if (!window.confirm(`¿Eliminar la cámara "${name}"? Podrás restaurarla desde la papelera.`)) return

    try {
      const res = await fetch(`${apiBase}/cameras/${id}`, {
        method: 'DELETE'
      })
      if (res.ok) {
        fetchCameras()
        fetchDeletedCameras()
      }
    } catch (err) {
      alert('Error deleting camera')
    }
  }

  const handleRestoreCamera = async (id: number, name: string) => {
    try {
      const res = await fetch(`${apiBase}/cameras/${id}/restore`, {
        method: 'POST'
      })
      if (res.ok) {
        fetchCameras()
        fetchDeletedCameras()
      } else {
        alert(`Error al restaurar la cámara "${name}"`)
      }
    } catch (err) {
      alert('Error restaurando cámara')
    }
  }

  const renderDashboard = () => (
    <div className="dashboard-layout">
      <div className="glass main-content-card">
        <div className="card-header">
          <div className="header-titles">
            <h3>Live Monitoring</h3>
            <p className="card-subtitle">Real-time surveillance feeds</p>
          </div>
          <span className="badge">ACTIVE</span>
        </div>

        {cameras.length === 0 ? (
          <div className="empty-state">
            <div className="empty-icon">📹</div>
            <p>No active video streams</p>
            <button className="btn-primary" onClick={() => setShowAddModal(true)}>+ Add First Camera</button>
          </div>
        ) : (
          <div className="camera-grid">
            {cameras.map((cam) => (
              <div key={cameraId(cam)} className="camera-item glass">
                <div className="cam-preview-placeholder">
                  <span className="icon-large">📹</span>
                  <div className="cam-status-overlay">
                    {!cam.has_auth && <span className="auth-warning">🔐 AUTH?</span>}
                    <span className="live-dot-container"><span className="live-dot"></span> LIVE</span>
                  </div>
                </div>
                <div className="cam-details">
                  <span className="cam-name">{cam.name}</span>
                  <span className="cam-url-sub">{redactSource(cam.url)}</span>
                  <div className="cam-footer">
                    <button className="btn-view-live" onClick={() => setSelectedCam(cam)}>VIEW STREAM</button>
                    <button className="btn-mini-delete" onClick={() => handleDeleteCamera(cameraId(cam), cam.name)}>🗑️</button>
                  </div>
                </div>
              </div>
            ))}
          </div>
        )}
      </div>

      <div className="side-panel">
        <div className="glass side-card stats">
          <h3>System Health</h3>
          <div className="stat-group">
            <div className="stat-label"><span>CPU Usage</span><span>{Math.round(systemInfo.cpu)}%</span></div>
            <div className="progress-bar"><div className="fill" style={{width: `${systemInfo.cpu}%`}}></div></div>
          </div>
          <div className="stat-group">
            <div className="stat-label"><span>Memory</span><span>{Math.round(systemInfo.memory)}%</span></div>
            <div className="progress-bar"><div className="fill" style={{width: `${systemInfo.memory}%`}}></div></div>
          </div>
        </div>

        <div className="glass side-card actions">
          <h3>Quick Actions</h3>
          <div className="action-list">
            <button className="action-btn-wide" onClick={() => setShowAddModal(true)}>
              <span className="icon">➕</span> Add New Device
            </button>
            <button className="action-btn-wide" onClick={() => setCurrentView('cameras')}>
              <span className="icon">⚙️</span> Manage All
            </button>
          </div>
        </div>
      </div>
    </div>
  )

  const renderCamerasView = () => (
    <div className="view-container">
      <div className="view-header">
        <h2>Camera Management</h2>
        <div style={{display:'flex', gap:'0.75rem'}}>
          <button
            className="btn-secondary"
            onClick={() => { setShowTrash(!showTrash); fetchDeletedCameras() }}
          >
            🗑️ Papelera {deletedCameras.length > 0 && `(${deletedCameras.length})`}
          </button>
          <button className="btn-primary" onClick={() => setShowAddModal(true)}>
            <span>➕</span> Add Camera
          </button>
        </div>
      </div>

      {/* Tabla de cámaras activas */}
      <div className="glass full-width">
        <table className="cam-table">
          <thead>
            <tr>
              <th>Name</th>
              <th>Stream URL</th>
              <th>Type</th>
              <th>Status</th>
              <th>Actions</th>
            </tr>
          </thead>
          <tbody>
            {cameras.map((cam) => (
              <tr key={cameraId(cam)}>
                <td style={{fontWeight: 700}}>{cam.name}</td>
                <td style={{opacity: 0.6, fontFamily: 'monospace'}}>{redactSource(cam.url)}</td>
                <td>{cam.type || 'rtsp'}</td>
                <td>
                  <div className="status-cell">
                    <span className={`dot ${cam.has_auth ? 'active' : 'warning'}`}></span>
                    {cam.has_auth ? 'Connected' : 'Credentials Required'}
                  </div>
                </td>
                <td>
                  <div className="actions-cell">
                    <button className="btn-action" title="View Stream" onClick={() => setSelectedCam(cam)}>👁️</button>
                    <button className="btn-action red" title="Delete Camera" onClick={() => handleDeleteCamera(cameraId(cam), cam.name)}>🗑️</button>
                  </div>
                </td>
              </tr>
            ))}
            {cameras.length === 0 && (
              <tr>
                <td colSpan={5} className="empty-table-msg">No cameras registered.</td>
              </tr>
            )}
          </tbody>
        </table>
      </div>

      {/* Papelera — cámaras eliminadas */}
      {showTrash && (
        <div className="glass full-width" style={{marginTop: '1.5rem'}}>
          <div style={{padding: '1rem 1.25rem', borderBottom: '1px solid rgba(255,255,255,0.08)'}}>
            <h3 style={{margin: 0}}>🗑️ Papelera — Cámaras Eliminadas</h3>
            <p style={{margin: '0.25rem 0 0', opacity: 0.6, fontSize: '0.85rem'}}>Puedes restaurar cualquier cámara eliminada aquí.</p>
          </div>
          <table className="cam-table">
            <thead>
              <tr>
                <th>Name</th>
                <th>Stream URL</th>
                <th>Type</th>
                <th>Eliminada</th>
                <th>Actions</th>
              </tr>
            </thead>
            <tbody>
              {deletedCameras.map((cam) => (
                <tr key={cameraId(cam)} style={{opacity: 0.7}}>
                  <td style={{fontWeight: 700}}>{cam.name}</td>
                  <td style={{opacity: 0.6, fontFamily: 'monospace'}}>{redactSource(cam.url)}</td>
                  <td>{cam.type || 'rtsp'}</td>
                  <td style={{fontSize: '0.8rem', opacity: 0.5}}>
                    {deletedAt(cam) ? new Date(deletedAt(cam)).toLocaleString() : '—'}
                  </td>
                  <td>
                    <div className="actions-cell">
                      <button
                        className="btn-action"
                        title="Restaurar cámara"
                        onClick={() => handleRestoreCamera(cameraId(cam), cam.name)}
                      >♻️ Restaurar</button>
                    </div>
                  </td>
                </tr>
              ))}
              {deletedCameras.length === 0 && (
                <tr>
                  <td colSpan={5} className="empty-table-msg">La papelera está vacía.</td>
                </tr>
              )}
            </tbody>
          </table>
        </div>
      )}
    </div>
  )

  return (
    <div className="app-root">
      <div className="liquid-bg">
        <div className="blob"></div>
        <div className="blob blob-2"></div>
      </div>

      <div className="app-container">
        <aside className="glass sidebar">
          <div className="logo-area">
            <div className="logo-icon">S</div>
            <div className="logo-text">SCRYVEX</div>
          </div>
          <ul className="nav-links">
            <li className={currentView === 'dashboard' ? 'active' : ''} onClick={() => setCurrentView('dashboard')}>Dashboard</li>
            <li className={currentView === 'cameras' ? 'active' : ''} onClick={() => setCurrentView('cameras')}>Cameras</li>
            <li onClick={() => alert('Coming soon...')}>Events</li>
            <li onClick={() => alert('Coming soon...')}>Settings</li>
          </ul>
          <div className="sidebar-footer">
            <div className="version-tag">v2.0.0 PRO</div>
          </div>
        </aside>

        <main className="main-content">
          <header className="glass topbar">
            <div className="topbar-left">
              <span className="topbar-title">
                {currentView === 'dashboard' ? 'System Dashboard' : 'Camera Management'}
              </span>
            </div>
            <div className="topbar-right">
              <span className={`status-pill ${status ? 'ok' : 'offline'}`}>
                {status ? '● ONLINE' : '○ OFFLINE'}
              </span>
            </div>
          </header>

          <div className="content-area">
            {currentView === 'dashboard' && renderDashboard()}
            {currentView === 'cameras' && renderCamerasView()}
          </div>
        </main>
      </div>

      {/* Modal agregar cámara */}
      {showAddModal && (
        <div className="modal-overlay" onClick={() => setShowAddModal(false)}>
          <div className="modal-glass" onClick={e => e.stopPropagation()}>
            <div className="modal-header">
              <h3>Add New Camera</h3>
              <button className="modal-close" onClick={() => setShowAddModal(false)}>✕</button>
            </div>
            <form onSubmit={handleAddCamera} className="modal-form">
              <div className="form-group">
                <label>Camera Name</label>
                <input
                  type="text"
                  placeholder="e.g. Front Door"
                  value={newCam.name}
                  onChange={e => setNewCam({...newCam, name: e.target.value})}
                  required
                />
              </div>
              <div className="form-group">
                <label>Provider</label>
                <select
                  value={newCam.type}
                  onChange={e => setNewCam({...emptyCam, name: newCam.name, type: e.target.value})}
                >
                  <option value="rtsp">RTSP</option>
                  <option value="http">HTTP / MJPEG</option>
                  <option value="onvif">ONVIF</option>
                  <option value="ring">Ring</option>
                  <option value="nest">Google Nest</option>
                  <option value="wyze">Wyze Bridge</option>
                  <option value="vicohome">VicoHome</option>
                </select>
              </div>

              {(newCam.type === 'rtsp' || newCam.type === 'http') && (
                <>
                  <div className="form-group">
                    <label>Stream URL</label>
                    <input
                      type="text"
                      placeholder={newCam.type === 'rtsp' ? 'rtsp://192.168.1.x:554/stream' : 'http://192.168.1.x/video.mjpeg'}
                      value={newCam.url}
                      onChange={e => setNewCam({...newCam, url: e.target.value})}
                      required
                    />
                  </div>
                  <div className="form-row">
                    <div className="form-group">
                      <label>Username <span style={{opacity:0.5}}>(optional)</span></label>
                      <input
                        type="text"
                        placeholder="admin"
                        value={newCam.username}
                        onChange={e => setNewCam({...newCam, username: e.target.value})}
                      />
                    </div>
                    <div className="form-group">
                      <label>Password <span style={{opacity:0.5}}>(optional)</span></label>
                      <input
                        type="password"
                        placeholder="Password"
                        value={newCam.password}
                        onChange={e => setNewCam({...newCam, password: e.target.value})}
                      />
                    </div>
                  </div>
                </>
              )}

              {newCam.type === 'onvif' && (
                <>
                  <div className="form-group">
                    <label>ONVIF Host or URL</label>
                    <input
                      type="text"
                      placeholder="192.168.1.50 or onvif://192.168.1.50"
                      value={newCam.host}
                      onChange={e => setNewCam({...newCam, host: e.target.value, url: e.target.value})}
                      required
                    />
                  </div>
                  <div className="form-row">
                    <div className="form-group">
                      <label>Username</label>
                      <input
                        type="text"
                        placeholder="admin"
                        value={newCam.username}
                        onChange={e => setNewCam({...newCam, username: e.target.value})}
                      />
                    </div>
                    <div className="form-group">
                      <label>Password</label>
                      <input
                        type="password"
                        placeholder="Password"
                        value={newCam.password}
                        onChange={e => setNewCam({...newCam, password: e.target.value})}
                      />
                    </div>
                  </div>
                </>
              )}

              {newCam.type === 'ring' && (
                <>
                  <div className="form-group">
                    <label>Ring Device ID</label>
                    <input
                      type="text"
                      placeholder="717519101"
                      value={newCam.device_id}
                      onChange={e => setNewCam({...newCam, device_id: e.target.value})}
                      required
                    />
                  </div>
                  <div className="form-group">
                    <label>Ring Refresh Token</label>
                    <input
                      type="password"
                      placeholder="Ring refresh token"
                      value={newCam.refresh_token}
                      onChange={e => setNewCam({...newCam, refresh_token: e.target.value})}
                      required
                    />
                  </div>
                </>
              )}

              {newCam.type === 'nest' && (
                <>
                  <div className="form-row">
                    <div className="form-group">
                      <label>Project ID</label>
                      <input
                        type="text"
                        value={newCam.project_id}
                        onChange={e => setNewCam({...newCam, project_id: e.target.value})}
                        required
                      />
                    </div>
                    <div className="form-group">
                      <label>Device ID</label>
                      <input
                        type="text"
                        value={newCam.device_id}
                        onChange={e => setNewCam({...newCam, device_id: e.target.value})}
                        required
                      />
                    </div>
                  </div>
                  <div className="form-group">
                    <label>OAuth Client ID</label>
                    <input
                      type="text"
                      value={newCam.client_id}
                      onChange={e => setNewCam({...newCam, client_id: e.target.value})}
                      required
                    />
                  </div>
                  <div className="form-row">
                    <div className="form-group">
                      <label>Client Secret</label>
                      <input
                        type="password"
                        value={newCam.client_secret}
                        onChange={e => setNewCam({...newCam, client_secret: e.target.value})}
                        required
                      />
                    </div>
                    <div className="form-group">
                      <label>Refresh Token</label>
                      <input
                        type="password"
                        value={newCam.refresh_token}
                        onChange={e => setNewCam({...newCam, refresh_token: e.target.value})}
                        required
                      />
                    </div>
                  </div>
                </>
              )}

              {newCam.type === 'wyze' && (
                <>
                  <div className="form-group">
                    <label>RTSP URL or Wyze Bridge Host</label>
                    <input
                      type="text"
                      placeholder="rtsp://wyze-bridge:8554/camera-name"
                      value={newCam.url}
                      onChange={e => setNewCam({...newCam, url: e.target.value})}
                    />
                  </div>
                  <div className="form-row">
                    <div className="form-group">
                      <label>Bridge Host</label>
                      <input
                        type="text"
                        placeholder="wyze-bridge:8554"
                        value={newCam.bridge_host}
                        onChange={e => setNewCam({...newCam, bridge_host: e.target.value})}
                      />
                    </div>
                    <div className="form-group">
                      <label>Stream Name</label>
                      <input
                        type="text"
                        placeholder="front-door"
                        value={newCam.stream_name}
                        onChange={e => setNewCam({...newCam, stream_name: e.target.value})}
                      />
                    </div>
                  </div>
                </>
              )}

              {newCam.type === 'vicohome' && (
                <>
                  <div className="form-group">
                    <label>VicoHome Source</label>
                    <input
                      type="text"
                      placeholder="exec:/app/bin/stream-vicohome CameraName"
                      value={newCam.command || newCam.url}
                      onChange={e => setNewCam({...newCam, command: e.target.value, url: e.target.value})}
                      required
                    />
                  </div>
                </>
              )}

              <div className="modal-actions">
                <button type="button" className="btn-secondary" onClick={() => setShowAddModal(false)}>Cancel</button>
                <button type="submit" className="btn-primary">Save Camera</button>
              </div>
            </form>
          </div>
        </div>
      )}

      {/* Modal ver stream */}
      {selectedCam && (
        <div className="modal-overlay" onClick={() => setSelectedCam(null)}>
          <div className="modal-glass wide" onClick={e => e.stopPropagation()}>
            <div className="modal-header">
              <h3>📹 {selectedCam.name}</h3>
              <button className="modal-close" onClick={() => setSelectedCam(null)}>✕</button>
            </div>
            <div className="stream-container">
              <iframe
                src={`/go2rtc/stream.html?src=${encodeURIComponent(selectedCam.name)}&mode=webrtc`}
                style={{width:'100%', height:'400px', border:'none', borderRadius:'8px', background:'#000'}}
                allowFullScreen
                title={selectedCam.name}
              />
            </div>
          </div>
        </div>
      )}
    </div>
  )
}

export default App
