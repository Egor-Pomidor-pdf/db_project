import { useState, useEffect, useMemo } from 'react';
import { 
  Box, Typography, Drawer, List, ListItem, 
  ListItemText, CircularProgress, IconButton, TextField
} from '@mui/material';
import { Close, Delete, Search } from '@mui/icons-material';
import DateFinder from '../../components/DateFinder';
import axios from 'axios';
import { API_URL, capitalize } from '../../utils/utils';
import { useOutletContext } from 'react-router-dom';


const ScheduleAdminPage = () => {
  const { currentLocation, currentLocationId, handleNotification } = useOutletContext();
  const [selectedDate, setSelectedDate] = useState(new Date().toLocaleDateString('sv-SE', { timeZone: 'Europe/Moscow' }));
  const [scheduleData, setScheduleData] = useState([]);
  const [loading, setLoading] = useState(false);
  const [drawerOpen, setDrawerOpen] = useState(false);
  const [currentForm, setCurrentForm] = useState(null);
  const [currentShift, setCurrentShift] = useState(null);
  const [filteredEmployees, setFilteredEmployees] = useState([]);
  const [searchTerm, setSearchTerm] = useState('');
  const [isEmployeesLoading, setIsEmployeesLoading] = useState(false);
  const [deletingShiftId, setDeletingShiftId] = useState(null);



  const fetchScheduleData = async () => {
    try {
      setLoading(true);
      const response = await axios.get(`${API_URL}workdays/schedule_admin`, {
        params: {
          date_now: selectedDate,
          location_id: currentLocationId
        }
      });
      setScheduleData(response.data || []);
    } catch (error) {
      console.error('Ошибка при загрузке расписания:', error);
      handleNotification('Ошибка при загрузке расписания:', 'error');
    } finally {
      setLoading(false);
    }
  };


  const fetchEmployeesByWorkType = async (workType, fio = null) => {
    try {
      setIsEmployeesLoading(true);
      const response = await axios.get(`${API_URL}employers/get_employer_by_work_type`, {
        params: {
          work_type: workType.toLowerCase(),
          fio: fio || undefined,
        }
      });
      return response.data || [];
    } catch (error) {
      console.error('Ошибка при загрузке сотрудников:', error);
      handleNotification('Ошибка при загрузке сотрудников:', 'error');
      return [];
    } finally {
      setIsEmployeesLoading(false);
    }
  };


  useEffect(() => {
    fetchScheduleData();
  }, [selectedDate, currentLocation]);


  const handleDateChange = (date) => {
    if (date) setSelectedDate(date);
  };


  const normalizeWorkType = (type) => {
    const types = {
      'хостес': 'Хостес',
      'менеджер': 'Хостес',
      'бармен': 'Бармен',
      'помощник бармена': 'Бармен',
      'кальянный мастер': 'Кальянный мастер',
      'помощник кальянного мастера': 'Кальянный мастер'
    };
    return types[type.toLowerCase()] || type;
  };


  const groupedByWorkType = useMemo(() => {
    const groups = new Map(['Хостес', 'Бармен', 'Кальянный мастер'].map(type => [type, []]));
    for (const shift of scheduleData) {
      const type = normalizeWorkType(shift.employer_work_type);
      if (!groups.has(type)) groups.set(type, []);
      groups.get(type).push(shift);
    }
    return Array.from(groups, ([type, shifts]) => {
      const count = type === 'Хостес' ? 4 : type === 'Бармен' ? 5 : 6;
      // The shift number is a time slot. Several employees can share it.
      const slots = new Set([...Array.from({ length: count }, (_, i) => i + 1),
        ...shifts.map(shift => shift.number_work)]);
      return [type, [...slots].flatMap(number => [
        ...shifts.filter(shift => shift.number_work === number),
        { number_work: number },
      ])];
    });
  }, [scheduleData]);

  const available = (employees, number) => employees.filter(emp =>
    !scheduleData.some(row => row.employer_id === emp.id && row.number_work === number));

  const handleFormClick = async (workType, shiftNumber, shift) => {
    setCurrentForm({ workType, shiftNumber });
    setCurrentShift(shift);
    setSearchTerm('');
    setDrawerOpen(true);
    
    const employees = await fetchEmployeesByWorkType(workType);
    
    setFilteredEmployees(available(employees, shiftNumber));
  };


  const handleSearchSubmit = async (e) => {
    if (e) e.preventDefault();
    
    if (!currentForm?.workType) return;
    
    const employees = await fetchEmployeesByWorkType(
      currentForm.workType, 
      searchTerm.trim() || undefined
    );
    
    setFilteredEmployees(available(employees, currentForm.shiftNumber));
  };


  const handleEmployeeSelect = async (employee) => {
    if (!currentForm) return;
    
    try {
      if (currentShift) {
        await axios.put(`${API_URL}workdays/admin/${currentShift.id}/update_workday`, {
          id: currentShift.id,
          location_id: currentLocationId,  
          employer_id: employee.id,
          old_employer_id: currentShift.employer_id 
        });
      } else {
        await axios.post(`${API_URL}workdays/admin/add_workday`, {
          work_date: selectedDate,
          employer_id: employee.id,
          location_id: currentLocationId,
          number_work: currentForm.shiftNumber
        });
      }
      
      await fetchScheduleData();
      handleNotification('Успешно!');
      setDrawerOpen(false);
      setCurrentShift(null);
    } catch (error) {
      console.error('Ошибка при сохранении расписания:', error);
      handleNotification(error.response?.data?.detail || 'Не удалось сохранить смену', 'error');
    }
  };


  const handleDeleteShift = async (shiftId, employee_id) => {
    try {
      setDeletingShiftId(shiftId);
      await axios.delete(`${API_URL}workdays/admin/delete_workday`, {
        data: {
          id: shiftId,
          work_date: selectedDate,
          employer_id: employee_id,
          location_id: currentLocationId,
        },
      });
      await fetchScheduleData();
      handleNotification('Успешно!');
    } catch (error) {
      console.error('Ошибка при удалении смены:', error);
      handleNotification('Ошибка при удалении!', 'error');
    } finally {
      setDeletingShiftId(null);
    }
  };


  const handleKeyDown = (e) => {
    if (e.key === 'Enter') {
      handleSearchSubmit(e);
    }
  };


  return (
    <Box sx={{ 
      p: 3,
      backgroundColor: 'transparent',
      minHeight: '100vh',
      color: 'white'
    }}>
      <Typography variant="h4" sx={{ 
        mb: 3, 
        textAlign: 'center',
        color: 'white',
        fontWeight: 'bold'
      }}>
        Администрирование расписания - {currentLocation}
      </Typography>


      <Box sx={{ display: 'flex', justifyContent: 'center', mb: 4 }}>
        <DateFinder 
          value={selectedDate}
          onChange={handleDateChange}
          onSubmit={handleDateChange}
        />
      </Box>


      {loading ? (
        <Box sx={{ display: 'flex', justifyContent: 'center', mt: 4 }}>
          <CircularProgress sx={{ color: '#c83a0a' }} />
        </Box>
      ) : (
        <Box sx={{ 
          display: 'flex', 
          gap: 4, 
          mt: 3,
          justifyContent: 'center',
          flexWrap: 'wrap'
        }}>
          {groupedByWorkType.map(([workType, slots]) => {
            const displayName = workType === 'Хостес' ? 'Хостес/Менеджер' : workType;
            
            return (
              <Box key={workType} sx={{ 
                backgroundColor: 'transparent',
                p: 3,
                borderRadius: 2,
                minWidth: 300,
                border: '1px solid white',
                transition: 'all 0.3s ease',
                '&:hover': {
                  boxShadow: '0 8px 24px rgba(200, 58, 10, 0.2)',
                  borderColor: '#c83a0a'
                }
              }}>
                <Typography variant="h6" sx={{ 
                  mb: 2, 
                  color: 'white',
                  textAlign: 'center',
                  borderBottom: '1px solid white',
                  pb: 1
                }}>
                  {displayName}
                </Typography>
                
                {slots.map((slot, index) => {
                  const shift = slot.id ? slot : null;
                  return (
                    <Box 
                      key={`${workType}-${index}`}
                      onClick={() => handleFormClick(workType, slot.number_work, shift)}
                      sx={{
                        p: 2,
                        mb: 2,
                        border: '1px solid white',
                        borderRadius: 1,
                        cursor: 'pointer',
                        display: 'flex',
                        alignItems: 'center',
                        justifyContent: 'space-between',
                        backgroundColor: 'transparent',
                        transition: 'all 0.3s ease',
                        '&:hover': {
                          backgroundColor: 'rgba(200, 58, 10, 0.2)',
                          borderColor: '#c83a0a'
                        }
                      }}
                    >
                      <Box>
                        <Typography>
                          № {slot.number_work} · {shift ? capitalize(shift.employer_fio) : '+ Добавить'}
                        </Typography>
                        {shift && shift.employer_work_type.toLowerCase().includes('помощник') && (
                          <Typography variant="caption" sx={{ color: '#aaa', display: 'block' }}>
                            (помощник)
                          </Typography>
                        )}
                      </Box>
                      {shift && (
                        <IconButton
                          onClick={(e) => {
                            e.stopPropagation();
                            handleDeleteShift(shift.id, shift.employer_id);
                          }}
                          sx={{ 
                            color: 'white', 
                            transition: 'all 0.3s ease',
                            '&:hover': { 
                              color: '#ff4444',
                              transform: 'scale(1.1)'
                            } 
                          }}
                          disabled={deletingShiftId === shift.id}
                        >
                          {deletingShiftId === shift.id ? (
                            <CircularProgress size={20} sx={{ color: '#c83a0a' }} />
                          ) : (
                            <Delete fontSize="small" />
                          )}
                        </IconButton>
                      )}
                    </Box>
                  );
                })}
              </Box>
            );
          })}
        </Box>
      )}


      <Drawer 
        anchor="right" 
        open={drawerOpen} 
        onClose={() => {
          setDrawerOpen(false);
          setCurrentShift(null);
        }}
        PaperProps={{
          sx: {
            backgroundColor: 'black',
            borderLeft: '1px solid white',
            color: 'white',
            width: 350
          }
        }}
      >
        <Box sx={{ p: 2 }}>
          <Box sx={{ display: 'flex', justifyContent: 'space-between', alignItems: 'center', mb: 2 }}>
            <Typography variant="h6">
              {currentShift ? 'Изменить' : 'Выберите'} {currentForm?.workType?.toLowerCase()}
            </Typography>
            <IconButton onClick={() => {
              setDrawerOpen(false);
              setCurrentShift(null);
            }} sx={{ color: 'white' }}>
              <Close />
            </IconButton>
          </Box>


          <Box component="form" onSubmit={handleSearchSubmit}>
            <TextField
              fullWidth
              variant="outlined"
              placeholder="Поиск по ФИО (нажмите Enter)"
              value={searchTerm}
              onChange={(e) => setSearchTerm(e.target.value)}
              onKeyDown={handleKeyDown}
              InputProps={{
                startAdornment: <Search sx={{ color: 'white', mr: 1 }} />,
                sx: { 
                  color: 'white', 
                  border: '1px solid white', 
                  borderRadius: 1,
                  '& .MuiOutlinedInput-notchedOutline': {
                    border: 'none'
                  }
                }
              }}
              sx={{ mb: 2 }}
            />
          </Box>


          <List sx={{ 
            maxHeight: '70vh', 
            overflow: 'auto',
            '&::-webkit-scrollbar': {
              width: '6px',
            },
            '&::-webkit-scrollbar-thumb': {
              backgroundColor: '#c83a0a',
              borderRadius: '3px',
            }
          }}>
            {isEmployeesLoading ? (
              <Box sx={{ display: 'flex', justifyContent: 'center', mt: 2 }}>
                <CircularProgress size={30} sx={{ color: '#c83a0a' }} />
              </Box>
            ) : filteredEmployees.length > 0 ? (
              filteredEmployees.map(employee => (
                <ListItem 
                  key={employee.id}
                  onClick={() => handleEmployeeSelect(employee)}
                  sx={{
                    border: '1px solid white',
                    borderRadius: 1,
                    mb: 1,
                    cursor: 'pointer',
                    backgroundColor: currentShift?.employer_id === employee.id ? 'rgba(200, 58, 10, 0.3)' : 'transparent',
                    '&:hover': { 
                      borderColor: '#c83a0a',
                      backgroundColor: 'rgba(200, 58, 10, 0.2)'
                    }
                  }}
                >
                  <ListItemText 
                    primary={capitalize(employee.fio)} 
                    primaryTypographyProps={{ color: 'white' }}
                  />
                </ListItem>
              ))
            ) : (
              <Typography sx={{ 
                textAlign: 'center', 
                mt: 2,
                color: 'white'
              }}>
                Сотрудники не найдены
              </Typography>
            )}
          </List>
        </Box>
      </Drawer>
    </Box>
  );
};


export default ScheduleAdminPage;
