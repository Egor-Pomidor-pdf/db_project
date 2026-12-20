import React, { useState } from 'react';
import {
  Dialog,
  DialogTitle,
  DialogContent,
  DialogActions,
  TextField,
  Button,
  IconButton,
  CircularProgress,
  Typography,
  Box,
  InputAdornment
} from '@mui/material';
import { Close, Visibility, VisibilityOff } from '@mui/icons-material';
import axios from 'axios';
import { tokenStorage } from '../../tokenStorage';
import { API_URL, validPassword } from '../../utils/utils';


export default function PasswordDialog({ open, onClose, handleNotification }) {
  const [currentPassword, setCurrentPassword] = useState('');
  const [newPassword, setNewPassword] = useState('');
  const [confirmPassword, setConfirmPassword] = useState('');

  const [fieldError, setFieldError] = useState('');
  const [loading, setLoading] = useState(false);
  
  const [showCurrentPassword, setShowCurrentPassword] = useState(false);
  const [showNewPassword, setShowNewPassword] = useState(false);
  const [showConfirmPassword, setShowConfirmPassword] = useState(false);

  const validate = () => {
    if (!currentPassword) {
      setFieldError('Текущий пароль обязателен');
      return false;
    }
    if (!newPassword) {
      setFieldError('Новый пароль обязателен');
      return false;
    }
    if (!validPassword(newPassword)) {
      setFieldError('Пароль от 12 символов до 72 байт');
      return false;
    }
    if (newPassword !== confirmPassword) {
      setFieldError('Пароли не совпадают');
      return false;
    }
    return true;
  };

  const handleSubmit = async () => {
    if (!validate()) return;
    setLoading(true);
    setFieldError('');

    try {
      await axios.post(
        `${API_URL}auth/change-password`,
        {
          current_password: currentPassword,
          new_password: newPassword
        },
        {
          withCredentials: true,
          headers: {
            'Content-Type': 'application/json'
          }
        }
      );

      tokenStorage.remove();
      window.location.replace('/login');
    } catch (error) {
      console.error('Ошибка при обновлении пароля:', error);
      const msg =
        error.response?.data?.detail === 'Неверный текущий пароль'
          ? 'Неверный текущий пароль'
          : error.response?.data?.message || 'Ошибка при обновлении пароля';

      setFieldError(msg);
      handleNotification(msg, 'error');
    } finally {
      setLoading(false);
    }
  };


  const textFieldStyles = {
    '& .MuiOutlinedInput-root': {
      '& fieldset': { borderColor: '#ffffff' },
      '&:hover fieldset': { borderColor: '#c83a0a' },
      '&.Mui-focused fieldset': { borderColor: '#c83a0a' }
    },
    '& .MuiInputLabel-root': {
      color: '#ffffff',
      '&.Mui-focused': { color: '#c83a0a' }
    },
    '& .MuiInputBase-input': { color: '#ffffff' },
    '& .MuiFormHelperText-root': { color: '#ffffff' }
  };

  const handleClose = () => {
    if (loading) return;
    setFieldError('');
    setCurrentPassword('');
    setNewPassword('');
    setConfirmPassword('');
    onClose();
  };

  return (
    <Dialog
      open={open}
      onClose={handleClose}
      maxWidth="xs"
      fullWidth
      PaperProps={{
        sx: {
          backgroundColor: 'black',
          color: '#ffffff',
          borderRadius: '8px',
          border: '1px solid #c83a0a'
        }
      }}
    >
      <DialogTitle
        sx={{
          p: 2,
          borderBottom: '1px solid #c83a0a',
          display: 'flex',
          justifyContent: 'space-between',
          alignItems: 'center'
        }}
      >
        <Typography variant="h6" fontWeight="bold" sx={{ color: '#c83a0a' }}>
          Изменить пароль
        </Typography>
        <IconButton
          sx={{ color: '#ffffff', '&:hover': { color: '#c83a0a' } }}
          onClick={handleClose}
          disabled={loading}
        >
          <Close />
        </IconButton>
      </DialogTitle>

      <DialogContent sx={{ p: 2, backgroundColor: 'transparent', position: 'relative' }}>
        {loading && (
          <Box
            sx={{
              position: 'absolute',
              inset: 0,
              display: 'flex',
              justifyContent: 'center',
              alignItems: 'center',
              backgroundColor: 'rgba(0,0,0,0.7)',
              zIndex: 1
            }}
          >
            <CircularProgress size={60} sx={{ color: '#c83a0a' }} />
          </Box>
        )}

        <TextField
          fullWidth
          label="Текущий пароль"
          type={showCurrentPassword ? 'text' : 'password'}
          value={currentPassword}
          onChange={(e) => {
            setCurrentPassword(e.target.value);
            setFieldError('');
          }}
          sx={textFieldStyles}
          margin="normal"
          InputProps={{
            endAdornment: (
              <InputAdornment position="end">
                <IconButton
                  onClick={() => setShowCurrentPassword(!showCurrentPassword)}
                  edge="end"
                  sx={{ color: '#ffffff' }}
                >
                  {showCurrentPassword ? <VisibilityOff /> : <Visibility />}
                </IconButton>
              </InputAdornment>
            )
          }}
        />

        <TextField
          fullWidth
          label="Новый пароль"
          type={showNewPassword ? 'text' : 'password'}
          value={newPassword}
          onChange={(e) => {
            setNewPassword(e.target.value);
            setFieldError('');
          }}
          error={!!fieldError}
          helperText={fieldError}
          sx={textFieldStyles}
          margin="normal"
          InputProps={{
            endAdornment: (
              <InputAdornment position="end">
                <IconButton
                  onClick={() => setShowNewPassword(!showNewPassword)}
                  edge="end"
                  sx={{ color: '#ffffff' }}
                >
                  {showNewPassword ? <VisibilityOff /> : <Visibility />}
                </IconButton>
              </InputAdornment>
            )
          }}
        />

        <TextField
          fullWidth
          label="Подтвердите новый пароль"
          type={showConfirmPassword ? 'text' : 'password'}
          value={confirmPassword}
          onChange={(e) => {
            setConfirmPassword(e.target.value);
            setFieldError('');
          }}
          error={!!fieldError}
          sx={textFieldStyles}
          margin="normal"
          InputProps={{
            endAdornment: (
              <InputAdornment position="end">
                <IconButton
                  onClick={() => setShowConfirmPassword(!showConfirmPassword)}
                  edge="end"
                  sx={{ color: '#ffffff' }}
                >
                  {showConfirmPassword ? <VisibilityOff /> : <Visibility />}
                </IconButton>
              </InputAdornment>
            )
          }}
        />
      </DialogContent>

      <DialogActions
        sx={{
          p: 2,
          borderTop: '1px solid #c83a0a',
          backgroundColor: 'transparent'
        }}
      >
        <Button
          sx={{ color: '#ffffff', '&:hover': { color: '#c83a0a' } }}
          onClick={handleClose}
          disabled={loading}
        >
          Отмена
        </Button>
        <Button
          onClick={handleSubmit}
          variant="contained"
          disabled={loading || !currentPassword || !newPassword || !confirmPassword}
          sx={{
            backgroundColor: '#c83a0a',
            color: '#ffffff',
            '&:hover': { backgroundColor: '#e04b1a' },
            '&.Mui-disabled': {
              backgroundColor: 'rgba(200, 58, 10, 0.5)',
              color: 'rgba(255, 255, 255, 0.5)'
            }
          }}
        >
          Сохранить
        </Button>
      </DialogActions>
    </Dialog>
  );
}
