import { useSession } from '../session';
// src/components/EmployeeDialog.jsx
import { useState, useEffect } from 'react';
import {
  Dialog,
  DialogTitle,
  DialogContent,
  DialogActions,
  TextField,
  Button,
  Chip,
  Box,
  Typography,
  IconButton,
  useMediaQuery,
  FormControl,
  Select,
  MenuItem,
  CircularProgress,
  Checkbox,
  FormControlLabel
} from '@mui/material';
import { Close, Add } from '@mui/icons-material';
import { LocalizationProvider, DatePicker } from '@mui/x-date-pickers';
import { AdapterDayjs } from '@mui/x-date-pickers/AdapterDayjs';
import dayjs from 'dayjs';
import axios from 'axios';
import { useOutletContext } from 'react-router-dom';
import { API_URL, capitalize } from '../utils/utils';

// Константы
const workTypeOptions = [
  'Бармен',
  'Старший бармен',
  'Помощник Бармена',
  'Кальянный мастер',
  'Старший кальянный мастер',
  'Помощник кальянного мастера',
  'Хостес',
  'Менеджер'
];

const initialFormData = (locationId) => ({
  email: '',
  is_admin: false,
  date_of_birth: dayjs().subtract(18, 'year'),
  fio: '',
  work_type_select: '', // ← из списка
  work_type_custom: '', // ← ввод вручную
  contacts: [],
  description: '',
  photo: null,
  location_id: locationId
});

const textFieldStyles = {
  '& .MuiOutlinedInput-root': {
    '& fieldset': { borderColor: '#424242' },
    '&:hover fieldset': { borderColor: '#c83a0a' },
    '&.Mui-focused fieldset': { borderColor: '#c83a0a' }
  },
  '& .MuiInputLabel-root': { color: '#ffffff', '&.Mui-focused': { color: '#c83a0a' } },
  '& .MuiInputBase-input': { color: '#ffffff' }
};

export default function EmployerDialog({
  open,
  onClose,
  onSave,
  employee,
  locationId,
}) {
  const { handleNotification } = useOutletContext();
  const fullScreen = useMediaQuery('(max-width:600px)');
  const [formData, setFormData] = useState(initialFormData(locationId));
  const [newContact, setNewContact] = useState('');
  const [errors, setErrors] = useState({});
  const [loading, setLoading] = useState(false);

  // Инициализация формы
  useEffect(() => {
    if (open) {
      if (employee) {
        // Определяем, откуда пришла должность
        const isStandardWorkType = workTypeOptions.find(
          opt => opt.toLowerCase() === employee.work_type?.toLowerCase()
        );

        setFormData({
          ...employee,
          is_admin: employee.is_admin || false,
          work_type_select: isStandardWorkType || '',
          work_type_custom: isStandardWorkType ? '' : (employee.work_type || ''),
          location_id: employee.location_id || locationId,
        });
      } else {
        setFormData(initialFormData(locationId));
      }
    }
  }, [open, employee, locationId]);

  // Обработчики
  const handleDialogClose = () => {
    setFormData(initialFormData(locationId));
    setErrors({});
    setNewContact('');
    onClose();
  };

  const handleChange = (e) => {
    const { name, value, type, checked } = e.target;
    
    if (name === 'work_type_select') {
      // Выбрали из списка → сбросить custom
      setFormData(prev => ({ 
        ...prev, 
        work_type_select: value,
        work_type_custom: ''
      }));
    } else if (name === 'work_type_custom') {
      // Ввели вручную → сбросить select
      setFormData(prev => ({ 
        ...prev, 
        work_type_custom: capitalize(value),
        work_type_select: ''
      }));
    } else {
      setFormData(prev => ({ 
        ...prev, 
        [name]: type === 'checkbox' ? checked : (name === 'fio' ? capitalize(value) : value)
      }));
    }
    
    if (errors[name]) setErrors(prev => ({ ...prev, [name]: '' }));
    if (errors.work_type) setErrors(prev => ({ ...prev, work_type: '' }));
  };

  const handleAddContact = () => {
    if (newContact && !formData.contacts.includes(newContact)) {
      setFormData(prev => ({ ...prev, contacts: [...prev.contacts, newContact] }));
      setNewContact('');
    }
  };

  const handleRemoveContact = (contactToRemove) => {
    setFormData(prev => ({
      ...prev,
      contacts: prev.contacts.filter(contact => contact !== contactToRemove)
    }));
  };

  const handleCreate = async (data) => {
    setLoading(true);
    try {
      // Определяем финальную должность
      const finalWorkType = data.work_type_select || data.work_type_custom;

      const response = await axios.post(
        `${API_URL}auth/admin/register`,
        {
          email: data.email,
          is_admin: data.is_admin,
          date_of_birth: data.date_of_birth.format('YYYY-MM-DD'),
          fio: data.fio,
          work_type: finalWorkType.toLowerCase(),
          contacts: data.contacts.length ? data.contacts : null,
          description: data.description || null,
          location_id: data.location_id
        },
        { headers: { 'Content-Type': 'application/json' } }
      );
      return response.data;
    } finally {
      setLoading(false);
    }
  };

  const handleUpdate = async (data) => {
    setLoading(true);
    try {
      // Определяем финальную должность
      const finalWorkType = data.work_type_select || data.work_type_custom;

      await axios.put(
        `${API_URL}employers/admin/edit_employer?employer_id=${employee.id}`,
        {
          is_admin: data.is_admin,
          work_type: finalWorkType.toLowerCase(),
          location_id: data.location_id,
        },
        { headers: { 'Content-Type': 'application/json' } }
      );
      return { ...employee, ...data, work_type: finalWorkType };
    } finally {
      setLoading(false);
    }
  };

  const handleSubmit = async () => {
    if (!validate()) return;

    try {
      const result = employee 
        ? await handleUpdate(formData) 
        : await handleCreate(formData);
      
      onSave(result);
      handleNotification('Успешно!')
      handleDialogClose();
    } catch (error) {
      handleNotification(
        error.response?.data?.detail || 'Произошла ошибка', 
        'error'
      );
    }
  };

  const validate = () => {
    const newErrors = {};
    
    if (!employee) {
      if (!formData.fio.trim()) newErrors.fio = 'Укажите ФИО';
      if (!formData.date_of_birth?.isValid()) newErrors.date_of_birth = 'Укажите дату рождения';
      if (!formData.email) newErrors.email = 'Обязательное поле';
    }
    
    // Хотя бы одно поле должности должно быть заполнено
    if (!formData.work_type_select && !formData.work_type_custom) {
      newErrors.work_type = 'Выберите должность из списка или укажите свою';
    }
    
    setErrors(newErrors);
    return Object.keys(newErrors).length === 0;
  };

  // Рендер полей для админ-режима
  const renderFields = () => {
    if (!employee) {
      return (
        <>
          <TextField
            fullWidth
            label="Email"
            name="email"
            value={formData.email}
            onChange={handleChange}
            error={!!errors.email}
            helperText={errors.email}
            sx={textFieldStyles}
            autoComplete="off"
          />
          <TextField
            fullWidth
            label="ФИО"
            name="fio"
            value={formData.fio}
            onChange={handleChange}
            error={!!errors.fio}
            helperText={errors.fio}
            sx={textFieldStyles}
          />
          <WorkTypeFields 
            selectValue={formData.work_type_select}
            customValue={formData.work_type_custom}
            onChange={handleChange}
            error={errors.work_type}
          />
          <DatePicker
            label="Дата рождения"
            value={formData.date_of_birth}
            onChange={(date) => setFormData(prev => ({ ...prev, date_of_birth: date }))}
            maxDate={dayjs().subtract(14, 'year')}
            slotProps={{
              textField: { fullWidth: true, sx: textFieldStyles, error: !!errors.date_of_birth, helperText: errors.date_of_birth },
              openPickerButton: { sx: { color: '#ffffff', '&:hover': { color: '#c83a0a' } } }
            }}
          />
          <FormControlLabel
            control={
              <Checkbox
                checked={formData.is_admin}
                onChange={handleChange}
                name="is_admin"
                sx={{ color: '#c83a0a', '&.Mui-checked': { color: '#c83a0a' } }}
              />
            }
            label="Администратор"
            sx={{ color: '#ffffff' }}
          />
          <ContactManager
            contacts={formData.contacts}
            newContact={newContact}
            onAdd={handleAddContact}
            onChange={setNewContact}
            onRemove={handleRemoveContact}
          />
        </>
      );
    }
    
    return (
      <>
        <WorkTypeFields 
          selectValue={formData.work_type_select}
          customValue={formData.work_type_custom}
          onChange={handleChange}
          error={errors.work_type}
        />
        <FormControlLabel
          control={
            <Checkbox
              checked={formData.is_admin}
              onChange={handleChange}
              name="is_admin"
              sx={{ color: '#c83a0a', '&.Mui-checked': { color: '#c83a0a' } }}
            />
          }
          label="Администратор"
          sx={{ color: '#ffffff' }}
        />
        <LocationSelect 
          value={formData.location_id}
          onChange={handleChange}
        />
      </>
    );
  };

  return (
    <LocalizationProvider dateAdapter={AdapterDayjs}>
      <Dialog
        open={open}
        onClose={handleDialogClose}
        fullScreen={fullScreen}
        maxWidth="sm"
        fullWidth
        PaperProps={{ sx: { backgroundColor: '#121212', color: '#ffffff', borderRadius: '8px' } }}
      >
        <DialogTitle sx={{ p: 2, borderBottom: '1px solid #c83a0a', display: 'flex', justifyContent: 'space-between', alignItems: 'center' }}>
          <Typography variant="h6" fontWeight="bold">
            {employee ? 'Редактирование сотрудника' : 'Добавление сотрудника'}
          </Typography>
          <IconButton sx={{ color: '#ffffff', '&:hover': { color: '#c83a0a' } }} onClick={handleDialogClose}>
            <Close />
          </IconButton>
        </DialogTitle>
        
        <DialogContent dividers sx={{ p: 2 }}>
          {loading && (
            <Box sx={{ 
              position: 'absolute', 
              top: 0, 
              left: 0, 
              right: 0, 
              bottom: 0, 
              display: 'flex', 
              justifyContent: 'center', 
              alignItems: 'center', 
              backgroundColor: 'rgba(0,0,0,0.7)', 
              zIndex: 1 
            }}>
              <CircularProgress size={60} sx={{ color: '#c83a0a' }} />
            </Box>
          )}
          
          <Box sx={{ display: 'flex', flexDirection: 'column', gap: 2 }}>
            {renderFields()}
          </Box>
        </DialogContent>
        
        <DialogActions sx={{ p: 2, borderTop: '1px solid #c83a0a' }}>
          <Button sx={{ color: '#ffffff', '&:hover': { color: '#c83a0a' } }} onClick={handleDialogClose}>
            Отмена
          </Button>
          <Button
            onClick={handleSubmit}
            variant="contained"
            disabled={loading}
            sx={{ bgcolor: '#c83a0a', color: '#ffffff', '&:hover': { bgcolor: '#e04b1a' } }}
          >
            {employee ? 'Сохранить' : 'Добавить'}
          </Button>
        </DialogActions>
      </Dialog>
    </LocalizationProvider>
  );
}

// === КОМПОНЕНТ: Два поля для должности ===
const WorkTypeFields = ({ selectValue, customValue, onChange, error }) => {
  const isSelectDisabled = !!customValue;
  const isCustomDisabled = !!selectValue;

  // Обработчик очистки Select
  const handleClearSelect = () => {
    const fakeEvent = {
      target: {
        name: 'work_type_select',
        value: ''
      }
    };
    onChange(fakeEvent);
  };

  return (
    <Box sx={{ display: 'flex', flexDirection: 'column', gap: 2 }}>
      <Typography variant="subtitle2" sx={{ color: '#ffffff', mb: -1 }}>
        Должность
      </Typography>

      {/* Выбор из списка */}
      <Box sx={{ position: 'relative' }}>
        <FormControl fullWidth>
          <Select
            value={selectValue || ''}
            name="work_type_select"
            onChange={onChange}
            disabled={isSelectDisabled}
            displayEmpty
            error={!!error}
            sx={{
              color: '#ffffff',
              '& .MuiOutlinedInput-notchedOutline': { borderColor: '#424242' },
              '&:hover .MuiOutlinedInput-notchedOutline': { borderColor: isSelectDisabled ? '#424242' : '#c83a0a' },
              '&.Mui-focused .MuiOutlinedInput-notchedOutline': { borderColor: '#c83a0a' },
              '& .MuiSelect-icon': { color: '#ffffff' },
              '&.Mui-disabled': {
                '& .MuiOutlinedInput-notchedOutline': { borderColor: '#2a2a2a' },
                '& .MuiSelect-icon': { color: '#666' }
              }
            }}
            MenuProps={{
              PaperProps: {
                sx: {
                  bgcolor: '#424242',
                  color: '#ffffff',
                  '& .MuiMenuItem-root': {
                    '&:hover': { backgroundColor: 'rgba(200, 58, 10, 0.1)' },
                    '&.Mui-selected': { backgroundColor: '#c83a0a' }
                  }
                }
              }
            }}
            renderValue={(selected) => selected ? capitalize(selected) : <em>Выберите из списка</em>}
          >
            <MenuItem value="" disabled sx={{ color: '#9e9e9e' }}>Выберите из списка</MenuItem>
            {workTypeOptions.map((option) => (
              <MenuItem key={option} value={option.toLowerCase()} sx={{ color: '#ffffff' }}>
                {option}
              </MenuItem>
            ))}
          </Select>
        </FormControl>

        {/* Кнопка очистки Select */}
        {selectValue && !isSelectDisabled && (
          <IconButton
            size="small"
            onClick={handleClearSelect}
            sx={{
              position: 'absolute',
              right: 35,
              top: '50%',
              transform: 'translateY(-50%)',
              color: '#ffffff',
              '&:hover': { 
                color: '#c83a0a',
                backgroundColor: 'rgba(200, 58, 10, 0.1)'
              }
            }}
          >
            <Close fontSize="small" />
          </IconButton>
        )}
      </Box>

      {/* Разделитель */}
      <Box sx={{ 
        display: 'flex', 
        alignItems: 'center', 
        gap: 1,
        my: -1
      }}>
        <Box sx={{ flex: 1, height: '1px', bgcolor: '#424242' }} />
        <Typography variant="caption" sx={{ color: '#999', px: 1 }}>
          или
        </Typography>
        <Box sx={{ flex: 1, height: '1px', bgcolor: '#424242' }} />
      </Box>

      {/* Ввод вручную */}
      <TextField
        fullWidth
        name="work_type_custom"
        value={customValue}
        onChange={onChange}
        disabled={isCustomDisabled}
        placeholder="Введите свою должность"
        error={!!error}
        sx={{
          ...textFieldStyles,
          '& .MuiInputBase-input.Mui-disabled': {
            WebkitTextFillColor: '#666',
            color: '#666'
          },
          '& .MuiOutlinedInput-root.Mui-disabled': {
            '& fieldset': { borderColor: '#2a2a2a' }
          }
        }}
      />

      {error && (
        <Typography variant="caption" color="error" sx={{ mt: -1 }}>
          {error}
        </Typography>
      )}

      {/* Подсказка */}
      <Typography variant="caption" sx={{ color: '#999', mt: -1 }}>
        {isSelectDisabled && '❌ Выбор из списка заблокирован. Очистите поле ниже, чтобы выбрать из списка.'}
        {isCustomDisabled && '❌ Ввод заблокирован. Нажмите ✕ справа от списка, чтобы ввести вручную.'}
        {!isSelectDisabled && !isCustomDisabled && 'Выберите из списка или введите свою должность'}
      </Typography>
    </Box>
  );
};

const LocationSelect = ({ value, onChange }) => {
  const { locationOptions } = useSession();
  return (
  <FormControl fullWidth>
    <Select
      value={value || ''}
      name="location_id"
      onChange={onChange}
      sx={{
        color: '#ffffff',
        '& .MuiOutlinedInput-notchedOutline': { borderColor: '#424242' },
        '&:hover .MuiOutlinedInput-notchedOutline': { borderColor: '#c83a0a' },
        '&.Mui-focused .MuiOutlinedInput-notchedOutline': { borderColor: '#c83a0a' },
        '& .MuiSelect-icon': { color: '#ffffff' }
      }}
      MenuProps={{
        PaperProps: {
          sx: {
            bgcolor: '#424242',
            color: '#ffffff',
            '& .MuiMenuItem-root': {
              '&:hover': { backgroundColor: 'rgba(200, 58, 10, 0.1)' },
              '&.Mui-selected': { backgroundColor: '#c83a0a' }
            }
          }
        }
      }}
    >
      {locationOptions.map((loc) => (
        <MenuItem key={loc.value} value={loc.value}>
          {loc.label}
        </MenuItem>
      ))}
    </Select>
  </FormControl>
);
};

const ContactManager = ({ contacts, newContact, onAdd, onChange, onRemove }) => (
  <Box sx={{ mt: 1 }}>
    <Typography variant="subtitle2" sx={{ mb: 1, color: '#ffffff' }}>Контакты</Typography>
    <Box sx={{ display: 'flex', gap: 1, mb: 1 }}>
      <TextField
        fullWidth
        size="small"
        value={newContact}
        onChange={(e) => onChange(e.target.value)}
        placeholder="Добавить контакт"
        sx={{
          '& .MuiOutlinedInput-root': {
            '& fieldset': { borderColor: '#424242' },
            '&:hover fieldset': { borderColor: '#c83a0a' },
            '&.Mui-focused fieldset': { borderColor: '#c83a0a' }
          },
          '& .MuiInputBase-input': { color: '#ffffff' }
        }}
      />
      <Button
        variant="outlined"
        onClick={onAdd}
        startIcon={<Add />}
        sx={{
          whiteSpace: 'nowrap',
          color: '#ffffff',
          borderColor: '#c83a0a',
          '&:hover': { borderColor: '#e04b1a', backgroundColor: 'rgba(200, 58, 10, 0.1)' }
        }}
      >
        Добавить
      </Button>
    </Box>
    <Box sx={{ display: 'flex', flexWrap: 'wrap', gap: 1 }}>
      {contacts.map((contact) => (
        <Chip
          key={contact}
          label={contact}
          onDelete={() => onRemove(contact)}
          sx={{
            color: '#ffffff',
            backgroundColor: '#424242',
            '& .MuiChip-deleteIcon': { color: '#ffffff', '&:hover': { color: '#c83a0a' } }
          }}
        />
      ))}
    </Box>
  </Box>
);
