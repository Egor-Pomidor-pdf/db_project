import { useState } from 'react'

const initialResponse = {
  title: 'Последний ответ',
  status: 'Пока пусто',
  payload: null,
}

function App() {
  const [apiBaseUrl, setApiBaseUrl] = useState(
    import.meta.env.VITE_API_BASE_URL || (import.meta.env.PROD ? window.location.origin : 'http://localhost')
  )
  const [registerForm, setRegisterForm] = useState({ email: '', password: '', first_name: '', last_name: '', phone: '' })
  const [loginForm, setLoginForm] = useState({ email: '', password: '' })
  const [refreshToken, setRefreshToken] = useState('')
  const [responseCard, setResponseCard] = useState(initialResponse)
  const [isLoading, setIsLoading] = useState(false)

  const updateCard = (title, status, payload) => {
    setResponseCard({ title, status, payload })
  }

  const request = async (title, path, options = {}) => {
    setIsLoading(true)

    try {
      const response = await fetch(`${apiBaseUrl}${path}`, {
        credentials: 'include',
        headers: {
          'Content-Type': 'application/json',
          ...(options.headers || {}),
        },
        ...options,
      })

      const rawText = await response.text()
      let data

      try {
        data = rawText ? JSON.parse(rawText) : null
      } catch {
        data = rawText
      }

      updateCard(
        title,
        `${response.status} ${response.statusText}`,
        data
      )

      if (data?.refresh_token) {
        setRefreshToken(data.refresh_token)
      }
    } catch (error) {
      updateCard(title, 'Network error', { message: error.message })
    } finally {
      setIsLoading(false)
    }
  }

  const handleRegister = async (event) => {
    event.preventDefault()
    await request('Регистрация', '/auth/register', {
      method: 'POST',
      body: JSON.stringify(registerForm),
    })
  }

  const handleLogin = async (event) => {
    event.preventDefault()
    await request('Логин', '/auth/login', {
      method: 'POST',
      body: JSON.stringify(loginForm),
    })
  }

  const handleRefresh = async (event) => {
    event.preventDefault()
    await request('Обновление токенов', '/auth/refresh', {
      method: 'POST',
      body: refreshToken ? JSON.stringify({ refresh_token: refreshToken }) : null,
    })
  }

  return (
    <div className="app-shell">
      <div className="ambient ambient-left" />
      <div className="ambient ambient-right" />

      <main className="app-frame">
        <section className="hero">
          <div>
            <span className="eyebrow">Identity Service</span>
            <h1>Тестовый интерфейс Identity Service</h1>
          </div>

          <label className="endpoint-card">
            <span className="field-label">API base URL</span>
            <input
              value={apiBaseUrl}
              onChange={(event) => setApiBaseUrl(event.target.value)}
              placeholder="http://localhost"
            />
          </label>
        </section>

        <section className="grid">
          <form className="panel" onSubmit={handleRegister}>
            <div className="panel-head">
              <h2>Регистрация</h2>
            </div>

            <label>
              <span className="field-label">Email</span>
              <input
                type="email"
                value={registerForm.email}
                onChange={(event) =>
                  setRegisterForm((prev) => ({ ...prev, email: event.target.value }))
                }
                placeholder="tester@example.com"
              />
            </label>

            <label>
              <span className="field-label">Password</span>
              <input
                type="password"
                value={registerForm.password}
                onChange={(event) =>
                  setRegisterForm((prev) => ({
                    ...prev,
                    password: event.target.value,
                  }))
                }
                placeholder="my-strong-password"
              />
            </label>

            {[
              ['first_name', 'Имя', 'text', 'given-name'],
              ['last_name', 'Фамилия', 'text', 'family-name'],
              ['phone', 'Телефон (необязательно)', 'tel', 'tel'],
            ].map(([field, label, type, autoComplete]) => (
              <label key={field}>
                <span className="field-label">{label}</span>
                <input
                  type={type}
                  autoComplete={autoComplete}
                  required={field !== 'phone'}
                  value={registerForm[field]}
                  onChange={(event) =>
                    setRegisterForm((prev) => ({ ...prev, [field]: event.target.value }))
                  }
                />
              </label>
            ))}

            <button className="primary-button" type="submit" disabled={isLoading}>
              Отправить register
            </button>
          </form>

          <form className="panel" onSubmit={handleLogin}>
            <div className="panel-head">
              <h2>Логин</h2>
            </div>

            <label>
              <span className="field-label">Email</span>
              <input
                type="email"
                value={loginForm.email}
                onChange={(event) =>
                  setLoginForm((prev) => ({ ...prev, email: event.target.value }))
                }
                placeholder="tester@example.com"
              />
            </label>

            <label>
              <span className="field-label">Password</span>
              <input
                type="password"
                value={loginForm.password}
                onChange={(event) =>
                  setLoginForm((prev) => ({ ...prev, password: event.target.value }))
                }
                placeholder="my-strong-password"
              />
            </label>

            <button className="primary-button" type="submit" disabled={isLoading}>
              Отправить login
            </button>
          </form>

          <form className="panel" onSubmit={handleRefresh}>
            <div className="panel-head">
              <h2>Refresh</h2>
            </div>

            <label>
              <span className="field-label">Refresh token</span>
              <textarea
                value={refreshToken}
                onChange={(event) => setRefreshToken(event.target.value)}
                placeholder="Если cookie уже стоит, поле можно оставить пустым"
                rows={5}
              />
            </label>

            <button className="primary-button" type="submit" disabled={isLoading}>
              Обновить токены
            </button>
          </form>
        </section>

        <section className="response-panel">
          <div className="response-head">
            <div>
              <span className="eyebrow">Inspector</span>
              <h2>{responseCard.title}</h2>
            </div>
            <span className="status-badge">{responseCard.status}</span>
          </div>

          <pre className="response-code">
            {JSON.stringify(responseCard.payload, null, 2) || 'Нет данных'}
          </pre>
        </section>
      </main>
    </div>
  )
}

export default App
