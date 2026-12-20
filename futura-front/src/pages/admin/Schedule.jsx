import dayjs from 'dayjs';
// src/pages/admin/SchedulePage.jsx (или src/pages/user/SchedulePage.jsx)
import { useState, useEffect, useMemo, useRef } from 'react';
import { useOutletContext } from 'react-router-dom';
import { 
  Box, Typography, Button, CircularProgress,
  Table, TableBody, TableCell, TableContainer, TableHead, TableRow,
  Grid, Card, CardContent, useMediaQuery
} from '@mui/material';
import { ChevronLeft, ChevronRight } from '@mui/icons-material';
import axios from 'axios';

import SimplePagination from '../../components/SimplePagination';
import Finder from '../../components/Finder';
import WorkTypeFinder from '../../components/WorkTypeFinder';
import { API_URL, capitalize } from '../../utils/utils';

export default function SchedulePage() {
  const { currentLocation, currentLocationId } = useOutletContext();
  const isMobile = useMediaQuery('(max-width:900px)');
  
  // Данные с сервера
  const [workdays, setWorkdays] = useState([]);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState(null);
  
  // UI состояние
  const [currentDate, setCurrentDate] = useState(new Date());
  const [searchTerm, setSearchTerm] = useState('');
  const [workTypeFilter, setWorkTypeFilter] = useState('');
  const [hoveredRow, setHoveredRow] = useState(null);
  const [hoveredColumn, setHoveredColumn] = useState(null);
  
  const tableRef = useRef(null);
  const isDragging = useRef(false);
  const startX = useRef(0);
  const scrollLeft = useRef(0);
  const abortControllerRef = useRef(null);

  // Клиентская пагинация (только для мобилок)
  const [pagination, setPagination] = useState({
    page: 1,
    limit: 10
  });


  // === ЗАГРУЗКА ДАННЫХ ===
  
  const fetchWorkdays = async () => {
    if (abortControllerRef.current) {
      abortControllerRef.current.abort();
    }

    abortControllerRef.current = new AbortController();

    try {
      setLoading(true);
      
      const rows = [];
      const signal = abortControllerRef.current.signal;
      for (let page = 1; ; page++) {
        const { data } = await axios.get(API_URL + 'workdays/get_workday_filter', {
          params: {
            date_now: dayjs(currentDate).format('YYYY-MM-01'),
            location_id: currentLocationId, page, limit: 500,
          },
          signal,
        });
        rows.push(...data);
        if (data.length < 500) break;
      }
      setWorkdays(rows);
      setError(null);
      
      // Сбрасываем на первую страницу при новой загрузке
      setPagination(prev => ({ ...prev, page: 1 }));
      
    } catch (err) {
      if (!axios.isCancel(err)) {
        setError(err.message);
        console.error('Fetch error:', err);
      }
    } finally {
      setLoading(false);
    }
  };

  // Загрузка при изменении даты или локации
  useEffect(() => {
    fetchWorkdays();

    return () => {
      if (abortControllerRef.current) {
        abortControllerRef.current.abort();
      }
    };
  }, [currentDate, currentLocation]);

  // === ЛОКАЛЬНАЯ ФИЛЬТРАЦИЯ ===

  const filteredWorkdays = useMemo(() => {
    let filtered = [...workdays];

    // Фильтр по ФИО
    if (searchTerm.trim()) {
      const search = searchTerm.toLowerCase().trim();
      filtered = filtered.filter(workday => 
        workday.employer_fio?.toLowerCase().includes(search)
      );
    }

    // Фильтр по типу работы
    if (workTypeFilter) {
      filtered = filtered.filter(workday => 
        workday.employer_work_type.toLowerCase() === workTypeFilter.toLowerCase()
      );
    }

    return filtered;
  }, [workdays, searchTerm, workTypeFilter]);

  // === ГРУППИРОВКА ДАННЫХ ===

  const daysInMonth = useMemo(() => {
    const year = currentDate.getFullYear();
    const month = currentDate.getMonth();
    const daysCount = new Date(year, month + 1, 0).getDate();
    
    return Array.from({ length: daysCount }, (_, i) => ({
      day: i + 1,
      date: new Date(year, month, i + 1)
    }));
  }, [currentDate]);

  const groupedWorkdays = useMemo(() => {
    const groups = {};
    
    filteredWorkdays.forEach(workday => {
      if (!groups[workday.employer_id]) {
        groups[workday.employer_id] = {
          employer: workday.employer_fio,
          work_type: workday.employer_work_type,
          days: {}
        };
      }
      const day = Number(workday.work_date.slice(-2));
      const days = groups[workday.employer_id].days;
      days[day] = [days[day], workday.number_work].filter(Boolean).join(', ');
    });
    
    return groups;
  }, [filteredWorkdays]);

  const allEmployees = useMemo(() => 
    Object.values(groupedWorkdays).sort((a, b) => 
      a.employer.localeCompare(b.employer)
    ),
    [groupedWorkdays]
  );

  // Клиентская пагинация: вычисляем текущую порцию (только для мобилок)
  const paginatedEmployees = useMemo(() => {
    if (!isMobile) {
      return allEmployees; // На десктопе показываем всех
    }
    
    const startIndex = (pagination.page - 1) * pagination.limit;
    const endIndex = startIndex + pagination.limit;
    return allEmployees.slice(startIndex, endIndex);
  }, [allEmployees, pagination.page, pagination.limit, isMobile]);

  // Определяем hasNext (только для мобилок)
  const hasNext = isMobile && (pagination.page * pagination.limit < allEmployees.length);

  // === ОБРАБОТЧИКИ ===

  const handleMouseDown = (e) => {
    if (!isMobile) {
      isDragging.current = true;
      startX.current = e.pageX - (tableRef.current?.offsetLeft || 0);
      scrollLeft.current = tableRef.current?.scrollLeft || 0;
      if (tableRef.current) tableRef.current.style.cursor = 'grabbing';
    }
  };

  const handleMouseMove = (e) => {
    if (!isMobile && isDragging.current && tableRef.current) {
      e.preventDefault();
      const x = e.pageX - (tableRef.current.offsetLeft || 0);
      const walk = (x - startX.current) * 2;
      tableRef.current.scrollLeft = scrollLeft.current - walk;
    }
  };

  const handleMouseUp = () => {
    if (!isMobile && tableRef.current) {
      isDragging.current = false;
      tableRef.current.style.cursor = 'grab';
    }
  };

  const handleCellMouseEnter = (rowIndex, columnIndex) => {
    if (!isMobile) {
      setHoveredRow(rowIndex);
      setHoveredColumn(columnIndex);
    }
  };

  const handleCellMouseLeave = () => {
    if (!isMobile) {
      setHoveredRow(null);
      setHoveredColumn(null);
    }
  };

  const handlePrevMonth = () => {
    setCurrentDate(prev => {
      const newDate = new Date(prev);
      newDate.setDate(1);
      newDate.setMonth(newDate.getMonth() - 1);
      return newDate;
    });
  };

  const handleNextMonth = () => {
    setCurrentDate(prev => {
      const newDate = new Date(prev);
      newDate.setDate(1);
      newDate.setMonth(newDate.getMonth() + 1);
      return newDate;
    });
  };

  const handleCurrentMonth = () => {
    setCurrentDate(new Date());
  };

  const handlePageChange = (event, newPage) => {
    setPagination(prev => ({ ...prev, page: newPage }));
  };

  // Сброс на первую страницу при изменении фильтров
  useEffect(() => {
    setPagination(prev => ({ ...prev, page: 1 }));
  }, [searchTerm, workTypeFilter]);

  // === ОТОБРАЖЕНИЕ ===

  const monthName = currentDate.toLocaleDateString('ru-RU', { 
    month: 'long', 
    year: 'numeric' 
  });

  if (error) {
    return (
      <Box sx={{ 
        p: 3, 
        textAlign: 'center', 
        backgroundColor: 'transparent' 
      }}>
        <Typography color="error">
          Ошибка загрузки расписания: {error}
        </Typography>
        <Button 
          variant="contained" 
          onClick={fetchWorkdays}
          sx={{ 
            mt: 2, 
            bgcolor: '#c83a0a', 
            '&:hover': { bgcolor: '#e04b1a' } 
          }}
        >
          Повторить попытку
        </Button>
      </Box>
    );
  }

  return (
    <Box sx={{ 
      p: { xs: 2, md: 3 },
      backgroundColor: 'transparent',
      minHeight: '100vh',
      color: 'white',
      display: 'flex',
      flexDirection: 'column',
      alignItems: 'center'
    }}>
      <Typography variant="h4" sx={{ 
        mb: 3, 
        textAlign: 'center',
        color: 'white',
        fontWeight: 'bold'
      }}>
        Расписание - {currentLocation}
      </Typography>

      {/* Фильтры и навигация */}
      <Grid container spacing={2} sx={{ mb: 4, width: '100%', maxWidth: '1200px' }}>
        <Grid item xs={12} md={6}>
          <Box sx={{ 
            display: 'flex', 
            gap: 2,
            flexDirection: { xs: 'column', sm: 'row' }
          }}>
            <Finder
              findBy="ФИО"
              value={searchTerm}
              onChange={setSearchTerm}
              sx={{ flex: 1 }}
            />
            <WorkTypeFinder
              value={workTypeFilter}
              onChange={setWorkTypeFilter}
              sx={{ flex: 1 }}
            />
          </Box>
        </Grid>
        
        <Grid item xs={12} md={6}>
          <Box sx={{
            display: 'flex',
            alignItems: 'center',
            justifyContent: { xs: 'center', md: 'flex-end' },
            gap: 1
          }}>
            <Button
              variant="outlined"
              onClick={handlePrevMonth}
              startIcon={<ChevronLeft />}
              sx={{
                color: 'white',
                borderColor: 'white',
                '&:hover': {
                  borderColor: '#c83a0a',
                  color: '#c83a0a'
                }
              }}
            >
              Пред.
            </Button>
            
            <Button
              variant="contained"
              onClick={handleCurrentMonth}
              sx={{
                mx: 1,
                bgcolor: '#c83a0a',
                '&:hover': { bgcolor: '#e04b1a' }
              }}
            >
              Текущий
            </Button>
            
            <Button
              variant="outlined"
              onClick={handleNextMonth}
              endIcon={<ChevronRight />}
              sx={{
                color: 'white',
                borderColor: 'white',
                '&:hover': {
                  borderColor: '#c83a0a',
                  color: '#c83a0a'
                }
              }}
            >
              След.
            </Button>
          </Box>
        </Grid>
      </Grid>

      {/* Заголовок месяца + счётчик */}
      <Box sx={{ 
        mb: 2, 
        textAlign: 'center',
        width: '100%',
        maxWidth: '1200px'
      }}>
        <Typography variant="h5" sx={{ color: 'white', mb: 1 }}>
          {monthName}
        </Typography>
        {!loading && allEmployees.length > 0 && (
          <Typography variant="body2" sx={{ color: 'rgba(255,255,255,0.7)' }}>
            {searchTerm || workTypeFilter 
              ? `Найдено сотрудников: ${allEmployees.length}`
              : `Всего сотрудников: ${allEmployees.length}`
            }
          </Typography>
        )}
      </Box>

      {/* Загрузка */}
      {loading ? (
        <Box sx={{ display: 'flex', justifyContent: 'center', mt: 4 }}>
          <CircularProgress size={60} sx={{ color: '#c83a0a' }} />
        </Box>
      ) : allEmployees.length === 0 ? (
        <Box sx={{ textAlign: 'center', mt: 4 }}>
          <Typography variant="h6" color="rgba(255,255,255,0.7)">
            {searchTerm || workTypeFilter 
              ? 'Ничего не найдено по заданным фильтрам' 
              : 'Нет данных за выбранный месяц'}
          </Typography>
        </Box>
      ) : isMobile ? (
        // === МОБИЛЬНАЯ ВЕРСИЯ (с клиентской пагинацией) ===
        <>
          <Box sx={{
            width: '100%',
            maxWidth: '900px',
            display: 'flex',
            flexDirection: 'column',
            alignItems: 'center',
            gap: 3,
            px: 2
          }}>
            {paginatedEmployees.map((employee) => (
              <Card key={employee.employer} sx={{
                width: '100%',
                maxWidth: '800px',
                backgroundColor: 'rgba(30, 30, 30, 0.8)',
                color: 'white',
                border: '1px solid rgba(255, 255, 255, 0.2)',
                borderRadius: 2
              }}>
                <CardContent>
                  <Typography variant="h6" sx={{ mb: 1, fontWeight: 'bold' }}>
                    {capitalize(employee.employer)}
                  </Typography>
                  <Typography color="#c83a0a" sx={{ mb: 2 }}>
                    {capitalize(employee.work_type)}
                  </Typography>
                  
                  <Grid container spacing={1}>
                    {daysInMonth.map(({ day, date }) => (
                      employee.days[day] && (
                        <Grid item xs={4} sm={3} key={day}>
                          <Box sx={{ 
                            p: 1,
                            border: '1px solid rgba(200, 58, 10, 0.3)',
                            borderRadius: 1,
                            textAlign: 'center',
                            bgcolor: 'rgba(30, 30, 30, 0.5)',
                            height: '100%',
                            display: 'flex',
                            flexDirection: 'column',
                            justifyContent: 'center'
                          }}>
                            <Typography variant="body2" sx={{ 
                              color: date.getDay() === 0 ? '#ff4444' : 
                                    date.getDay() === 6 ? '#c83a0a' : 'white'
                            }}>
                              {day} {date.toLocaleDateString('ru-RU', { weekday: 'short' }).replace('.', '')}
                            </Typography>
                            <Typography variant="body1" fontWeight="bold" sx={{ color: 'white' }}>
                              {employee.days[day]}
                            </Typography>
                          </Box>
                        </Grid>
                      )
                    ))}
                  </Grid>
                </CardContent>
              </Card>
            ))}
          </Box>

          {/* Клиентская пагинация (только для мобилок) */}
          {allEmployees.length > 0 && (
            <SimplePagination
              page={pagination.page}
              hasNext={hasNext}
              hasPrev={pagination.page > 1}
              onPageChange={handlePageChange}
              sx={{ mt: 2 }}
            />
          )}
        </>
      ) : (
        // === ДЕСКТОПНАЯ ВЕРСИЯ (без пагинации) ===
        <Box sx={{ 
          width: '100%',
          maxWidth: '1200px',
          overflow: 'hidden'
        }}>
          <TableContainer 
            ref={tableRef}
            sx={{ 
              maxHeight: 'calc(100vh - 300px)', 
              overflow: 'auto',
              border: '1px solid white',
              borderRadius: 2,
              backgroundColor: 'transparent',
              cursor: 'grab'
            }}
            onMouseDown={handleMouseDown}
            onMouseMove={handleMouseMove}
            onMouseUp={handleMouseUp}
            onMouseLeave={handleMouseUp}
          >
            <Table stickyHeader size="small">
              <TableHead>
                <TableRow>
                  <TableCell sx={{ 
                    width: 200, 
                    minWidth: 200,
                    backgroundColor: '#1e1e1e', 
                    color: 'white',
                    border: '1px solid white',
                    position: 'sticky',
                    left: 0,
                    zIndex: 15
                  }}>
                    Сотрудник
                  </TableCell>
                  <TableCell sx={{ 
                    width: 150,
                    minWidth: 150, 
                    backgroundColor: '#1e1e1e', 
                    color: 'white',
                    border: '1px solid white',
                    borderRight: '3px solid white',
                    position: 'sticky',
                    left: 200,
                    zIndex: 15
                  }}>
                    Должность
                  </TableCell>
                  {daysInMonth.map(({ day, date }, index) => (
                    <TableCell 
                      key={day} 
                      align="center"
                      onMouseEnter={() => handleCellMouseEnter(null, index)}
                      onMouseLeave={handleCellMouseLeave}
                      sx={{ 
                        minWidth: 50,
                        fontWeight: date.getDay() === 0 || date.getDay() === 6 ? 'bold' : 'normal',
                        color: date.getDay() === 0 ? '#ff4444' : 
                              date.getDay() === 6 ? '#c83a0a' : 'white',
                        backgroundColor: hoveredColumn === index ? 'rgba(200, 58, 10, 0.3)' : '#1e1e1e',
                        border: '1px solid white',
                        borderLeft: 'none',
                        zIndex: 2
                      }}
                    >
                      {day}
                    </TableCell>
                  ))}
                </TableRow>
              </TableHead>
              <TableBody>
                {allEmployees.map((employee, rowIndex) => (
                  <TableRow 
                    key={`${employee.employer}-${rowIndex}`}
                    sx={{ backgroundColor: 'transparent' }}
                  >
                    <TableCell sx={{ 
                      color: 'white', 
                      border: '1px solid white',
                      position: 'sticky',
                      left: 0,
                      zIndex: 12,
                      backgroundColor: rowIndex % 2 === 0 ? '#212121' : '#2a2a2a',
                      ...(hoveredRow === rowIndex && { backgroundColor: '#c8643c' })
                    }}>
                      {capitalize(employee.employer)}
                    </TableCell>
                    <TableCell sx={{ 
                      color: 'white', 
                      border: '1px solid white',
                      borderRight: '3px solid white',
                      position: 'sticky',
                      left: 200,
                      zIndex: 12,
                      backgroundColor: rowIndex % 2 === 0 ? '#212121' : '#2a2a2a',
                      ...(hoveredRow === rowIndex && { backgroundColor: '#c8643c' })
                    }}>
                      {capitalize(employee.work_type)}
                    </TableCell>
                    {daysInMonth.map(({ day }, colIndex) => (
                      <TableCell 
                        key={day} 
                        align="center"
                        onMouseEnter={() => handleCellMouseEnter(rowIndex, colIndex)}
                        onMouseLeave={handleCellMouseLeave}
                        sx={{ 
                          color: 'white',
                          border: '1px solid white',
                          borderLeft: 'none',
                          bgcolor: employee.days[day] ? 'rgba(200, 58, 10, 0.3)' : 
                            (hoveredRow === rowIndex || hoveredColumn === colIndex) ? 'rgba(200, 58, 10, 0.3)' : 
                            rowIndex % 2 === 0 ? '#212121' : '#2a2a2a'
                        }}
                      >
                        {employee.days[day] || ''}
                      </TableCell>
                    ))}
                  </TableRow>
                ))}
              </TableBody>
            </Table>
          </TableContainer>
        </Box>
      )}
    </Box>
  );
}
