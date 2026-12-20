import React, { useState } from 'react';
import { UserRound, LockKeyhole, LogIn, ChevronDown, ChevronUp, Eye, EyeOff } from 'lucide-react';
import './Login.css';
import { useNavigate } from 'react-router-dom';


const LoginForm = ({
  onSubmit,
  username,
  setUsername,
  password,
  setPassword,
  loading,
  notification,
}) => {
  const navigate = useNavigate();
  const [isAgree, setIsAgree] = useState(false);
  const [showAgreement, setShowAgreement] = useState(false);
  const [showPassword, setShowPassword] = useState(false);


  const handleSubmit = (e) => {
    e.preventDefault();
    if (isAgree) {
      onSubmit(e);
    }
  };


  const toggleAgreement = () => {
    setShowAgreement(!showAgreement);
  };

  const togglePasswordVisibility = () => {
    setShowPassword(!showPassword);
  };


  return (
    <div className="form-container">
      <div className="form-content">
        <h2 className="form-title">Войти в аккаунт</h2>
        
        {notification.message && (
          <div className={`notification notification-${notification.type}`}>
            {notification.message}
          </div>
        )}
        
        <form onSubmit={handleSubmit}>
          <div className="form-group">
            <div className="input-icon">
              <UserRound size={20} />
            </div>
            <input
              type="email"
              value={username}
              onChange={(e) => setUsername(e.target.value)}
              required
              placeholder="Email пользователя"
              disabled={loading}
            />
          </div>
          
          <div className="form-group password-input-wrapper">
            <div className="input-icon">
              <LockKeyhole size={20} />
            </div>
            <input
              type={showPassword ? 'text' : 'password'}
              value={password}
              onChange={(e) => setPassword(e.target.value)}
              required
              placeholder="Пароль"
              disabled={loading}
            />
            <button
              type="button"
              className="password-toggle-btn"
              onClick={togglePasswordVisibility}
              disabled={loading}
              tabIndex={-1}
            >
              {showPassword ? <EyeOff size={20} /> : <Eye size={20} />}
            </button>
          </div>
          
          <div className="form-options">
            <label className="remember-me">
              <input 
                type="checkbox" 
                checked={isAgree}
                onChange={() => setIsAgree(!isAgree)}
                disabled={loading} 
              />
              <span>Я согласен с условиями использования</span>
            </label>
            <button 
              type="button" 
              className="agreement-toggle"
              onClick={toggleAgreement}
            >
              {showAgreement ? <ChevronUp size={16} /> : <ChevronDown size={16} />}
            </button>
          </div>


          {showAgreement && (
            <div className="agreement-text">
              <h3>Соглашение о конфиденциальности</h3>
              <p>
                Используя данный ресурс, вы соглашаетесь с тем, что вся информация, 
                к которой вы получаете доступ, является конфиденциальной и предназначена 
                исключительно для вашего личного использования.
              </p>
              <p>
                Запрещается любое копирование, распространение или передача третьим лицам 
                любой информации, полученной через этот сайт, без явного письменного разрешения 
                администрации ресурса.
              </p>
              <p>
                Любое нарушение данного соглашения может повлечь за собой юридическую 
                ответственность в соответствии с действующим законодательством.
              </p>
              <p>
                Администрация сайта оставляет за собой право отслеживать действия пользователей 
                для обеспечения соблюдения данного соглашения и защиты конфиденциальной информации.
              </p>
            </div>
          )}
          
          <a href="/forgot-password" className="forgot-password" onClick={(e) => {
            e.preventDefault();
            navigate('/forgot-password');
          }}>
            Забыли пароль?
          </a>
          
          <button 
            type="submit" 
            className={`login-btn ${!isAgree ? 'login-btn-disabled' : ''}`} 
            disabled={loading || !isAgree}
          >
            {loading ? 'Загрузка...' : <><span>Войти</span><LogIn size={18} /></>}
          </button>
        </form>
      </div>
    </div>
  );
};


export default LoginForm;
