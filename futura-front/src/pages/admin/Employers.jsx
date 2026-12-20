// src/pages/admin/Employers.jsx
import { useState, useEffect, useRef } from 'react';
import { useOutletContext } from 'react-router-dom';
import { Box, Typography, Button, Grid, CircularProgress, useMediaQuery } from '@mui/material';
import { Add } from '@mui/icons-material';
import axios from 'axios';

import EmployerCard from '../../components/EmployerCard';
import EmployeeDialog from '../../components/EmployeeDialog';
import DeleteConfirmationDialog from '../../components/DeleteConfirmationDialog';
import SimplePagination from '../../components/SimplePagination';
import Finder from '../../components/Finder';
import WorkTypeFinder from '../../components/WorkTypeFinder';
import { API_URL, capitalize } from '../../utils/utils';

export default function Employers() {
  const { handleNotification, currentLocation, currentLocationId, mode } = useOutletContext();
  const [employees, setEmployees] = useState([]);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState(null);
  const [openDialog, setOpenDialog] = useState(false);
  const [currentEmployee, setCurrentEmployee] = useState(null);
  const [searchTerm, setSearchTerm] = useState('');
  const [workTypeFilter, setWorkTypeFilter] = useState('');
  const [deleteDialogOpen, setDeleteDialogOpen] = useState(false);
  const [employeeToDelete, setEmployeeToDelete] = useState(null);
  
  const abortControllerRef = useRef(null);
  const isMobile = useMediaQuery('(max-width:600px)');
  
  // Пагинация с hasNext
  const [pagination, setPagination] = useState({
    page: 1,
    limit: 10,
    hasNext: false
  });


  const fetchEmployees = async () => {
    // Отменяем предыдущий запрос
    if (abortControllerRef.current) {
      abortControllerRef.current.abort();
    }

    abortControllerRef.current = new AbortController();

    try {
      setLoading(true);
      
      const locationId = currentLocationId;
      const params = {
        page: pagination.page,
        limit: pagination.limit,
        ...(searchTerm && { fio: searchTerm.trim() }),
        ...(workTypeFilter && { work_type: workTypeFilter.trim() })
      };

      const response = await axios.get(
        `${API_URL}employers/get_list_employers/${locationId}`,
        { 
          params,
          signal: abortControllerRef.current.signal
        }
      );
      
      const items = response.data || [];
      setEmployees(items);
      setError(null);
      
      // Определяем hasNext
      setPagination(prev => ({
        ...prev,
        hasNext: items.length === prev.limit
      }));

    } catch (err) {
      if (!axios.isCancel(err)) {
        setError(err.message);
        console.error('Ошибка загрузки сотрудников:', err);
      }
    } finally {
      setLoading(false);
    }
  };

  useEffect(() => {
    fetchEmployees();

    return () => {
      if (abortControllerRef.current) {
        abortControllerRef.current.abort();
      }
    };
  }, [currentLocation, pagination.page, searchTerm, workTypeFilter]);

  const handlePageChange = (event, newPage) => {
    setPagination(prev => ({ ...prev, page: newPage }));
  };

  // Сброс на первую страницу при изменении фильтров
  useEffect(() => {
    setPagination(prev => ({ ...prev, page: 1 }));
  }, [searchTerm, workTypeFilter, currentLocation]);

  return (
    <Box sx={{ 
      p: isMobile ? 1 : 3,
      display: 'flex',
      flexDirection: 'column',
      minHeight: 'calc(100vh - 64px)'
    }}>
      <Typography variant="h5" sx={{ 
        mb: 3, 
        textAlign: 'center',
        fontSize: isMobile ? '1.5rem' : '2rem'
      }}>
        {currentLocation}/Сотрудники
      </Typography>
      
      <Box sx={{ 
        mb: 4, 
        display: 'flex', 
        flexDirection: 'column', 
        alignItems: 'center', 
        gap: 2 
      }}>
        <Grid container spacing={2} justifyContent="center" sx={{ 
          maxWidth: '800px', 
          width: '100%',
          px: isMobile ? 1 : 0
        }}>
          <Grid item xs={12} sm={6}>
            <Finder
              findBy={'ФИО'}             
              value={searchTerm}
              onChange={setSearchTerm}
            />
          </Grid>
          <Grid item xs={12} sm={6}>
            <WorkTypeFinder
              value={workTypeFilter}
              onChange={setWorkTypeFilter}
            />
          </Grid>
        </Grid>
        {mode === "admin" && (
          <Button
            variant="contained"
            startIcon={<Add />}
            onClick={() => setOpenDialog(true)}
            sx={{
              width: '200px',
              bgcolor: '#c83a0a',
              '&:hover': { bgcolor: '#e04b1a' }
            }}
          >
            Добавить
          </Button>
        )}
      </Box>

      {loading ? (
        <Box sx={{ display: 'flex', justifyContent: 'center', mt: 4 }}>
          <CircularProgress sx={{ color: '#c83a0a' }} />
        </Box>
      ) : error ? (
        <Typography color="error" textAlign="center">
          Ошибка загрузки: {error}
        </Typography>
      ) : (
        <>
          <Grid container spacing={isMobile ? 0 : 2} sx={{
            px: isMobile ? 1 : 0,
            width: '100%',
            justifyContent: 'center'
          }}>
            {employees.length === 0 ? (
              <Box sx={{ textAlign: 'center', mt: 4, color: '#ccc' }}>
                <Typography variant="h6">Сотрудники не найдены</Typography>
                <Typography variant="body2">Попробуйте изменить параметры поиска</Typography>
              </Box>
            ) : (
              employees.map(employee => (
                <Grid item 
                  xs={12} 
                  sm={6} 
                  md={4} 
                  key={employee.id}
                  sx={{
                    mb: isMobile ? 2 : 0,
                    display: 'flex',
                    justifyContent: 'center',
                    width: isMobile ? '100%' : 'auto',
                    maxWidth: isMobile ? '400px' : 'none'
                  }}
                >
                  <EmployerCard
                    employee={employee}
                    onEdit={() => {
                      setCurrentEmployee(employee);
                      setOpenDialog(true);
                    }}
                    onDelete={(employee) => { 
                      setEmployeeToDelete({
                        id: employee.id,
                        fio: employee.fio
                      });
                      setDeleteDialogOpen(true);
                    }}
                  />
                </Grid>
              ))
            )}
          </Grid>

          {/* Пагинация */}
          {!loading && (
            <SimplePagination
              page={pagination.page}
              hasNext={pagination.hasNext}
              hasPrev={pagination.page > 1}
              onPageChange={handlePageChange}
              sx={{ mt: 2 }}
            />
          )}
        </>
      )}

      <EmployeeDialog
        open={openDialog}
        onClose={() => {
          setOpenDialog(false);
          setCurrentEmployee(null);
        }}
        employee={currentEmployee}
        onSave={() => {
          fetchEmployees();
          setOpenDialog(false);
        }}
        locationId={currentLocationId}
      />

      <DeleteConfirmationDialog
        open={deleteDialogOpen}
        onClose={() => setDeleteDialogOpen(false)}
        onConfirm={async () => {
          try {
            await axios.delete(
              `${API_URL}employers/admin/delete_employer?employer_id=${employeeToDelete.id}`
            );
            handleNotification(`Сотрудник ${capitalize(employeeToDelete.fio)} удален`, 'success');
            fetchEmployees();
          } catch {
            handleNotification('Ошибка удаления', 'error');
          } finally {
            setDeleteDialogOpen(false);
          }
        }}
        title="Удаление сотрудника"
        content={`Вы уверены, что хотите удалить сотрудника ${capitalize(employeeToDelete?.fio)}?`}
      />
    </Box>
  );
}
