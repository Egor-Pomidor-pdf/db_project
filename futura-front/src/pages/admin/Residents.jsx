// src/pages/admin/Residents.jsx (или src/pages/user/Residents.jsx)
import { useState, useEffect, useRef } from 'react';
import { useOutletContext } from 'react-router-dom';
import { Box, Typography, Button, Grid, CircularProgress } from '@mui/material';
import { Add } from '@mui/icons-material';
import axios from 'axios';

import ResidentCard from '../../components/ResidentCard';
import ResidentDialog from '../../components/ResidentDialog';
import DeleteConfirmationDialog from '../../components/DeleteConfirmationDialog';
import SimplePagination from '../../components/SimplePagination';
import Finder from '../../components/Finder';
import { API_URL, capitalize } from '../../utils/utils';

export default function Residents() {
  const { handleNotification, mode } = useOutletContext();
  const [clients, setClients] = useState([]);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState(null);
  const [openDialog, setOpenDialog] = useState(false);
  const [currentClient, setCurrentClient] = useState(null);
  const [searchTerm, setSearchTerm] = useState('');
  const [deleteDialogOpen, setDeleteDialogOpen] = useState(false);
  const [clientToDelete, setClientToDelete] = useState(null);
  
  const abortControllerRef = useRef(null);
  const fetchTimeoutRef = useRef(null);
  
  // Пагинация с hasNext
  const [pagination, setPagination] = useState({
    page: 1,
    limit: 10,
    hasNext: false
  });

  const fetchClients = async () => {
    if (abortControllerRef.current) {
      abortControllerRef.current.abort();
    }

    abortControllerRef.current = new AbortController();

    try {
      setLoading(true);

      const params = {
        page: pagination.page,
        limit: pagination.limit
      };

      if (searchTerm && searchTerm.trim() !== '') {
        params.fio = searchTerm.trim();
      }

      const response = await axios.get(
        `${API_URL}residents/get_residents_by_filters`,
        { 
          params,
          signal: abortControllerRef.current.signal
        }
      );
      
      const items = response.data || [];
      setClients(items);
      setError(null);
      
      // Определяем hasNext
      setPagination(prev => ({
        ...prev,
        hasNext: items.length === prev.limit
      }));

    } catch (err) {
      if (!axios.isCancel(err)) {
        setError(err.message);
        console.error('Ошибка загрузки:', err);
      }
    } finally {
      setLoading(false);
    }
  };

  useEffect(() => {
    if (fetchTimeoutRef.current) {
      clearTimeout(fetchTimeoutRef.current);
    }

    fetchTimeoutRef.current = setTimeout(() => {
      fetchClients();
    }, 300);

    return () => {
      if (fetchTimeoutRef.current) {
        clearTimeout(fetchTimeoutRef.current);
      }
      if (abortControllerRef.current) {
        abortControllerRef.current.abort();
      }
    };
  }, [pagination.page, searchTerm]);

  // Сброс на первую страницу при изменении поиска
  useEffect(() => {
    setPagination(prev => ({ ...prev, page: 1 }));
  }, [searchTerm]);

  const handlePageChange = (event, newPage) => {
    setPagination(prev => ({ ...prev, page: newPage }));
  };

  const handleDelete = async (id) => {
    try {
      await axios.delete(`${API_URL}residents/admin/delete_resident?id=${id}`);
      handleNotification('Гость удален!', 'success');
      fetchClients();
    } catch (err) {
      console.error('Ошибка удаления:', err);
      handleNotification('Ошибка при удалении!', 'error');
    } finally {
      setDeleteDialogOpen(false);
    }
  };

  const handleOpenCreateDialog = () => {
    setCurrentClient(null);
    setOpenDialog(true);
  };

  const handleOpenEditDialog = (client) => {
    setCurrentClient(client);
    setOpenDialog(true);
  };

  const handleCloseDialog = () => {
    setOpenDialog(false);
    setCurrentClient(null);
  };

  if (error) {
    return (
      <Box sx={{ p: 3, textAlign: 'center', color: '#ffffff' }}>
        <Typography color="error">Ошибка загрузки: {error}</Typography>
        <Button
          variant="contained"
          onClick={fetchClients}
          sx={{ 
            mt: 2, 
            width: '200px', 
            maxWidth: '100%',
            bgcolor: '#c83a0a',
            '&:hover': { bgcolor: '#e04b1a' },
            color: '#ffffff'
          }}
        >
          Попробовать снова
        </Button>
      </Box>
    );
  }

  return (
    <Box sx={{ 
      p: 3,
      display: 'flex',
      flexDirection: 'column',
      minHeight: '100vh',
      position: 'relative'
    }}>
      <Typography variant="h4" sx={{ mb: 3, textAlign: 'center', color: '#ffffff' }}>
        Постоянные гости
      </Typography>
      
      <Box sx={{ 
        mb: 4, 
        display: 'flex', 
        flexDirection: 'column', 
        alignItems: 'center', 
        gap: 2 
      }}>
        <Box sx={{ maxWidth: '500px', width: '100%' }}>
          <Finder
            findBy={'ФИО'}
            value={searchTerm}
            onChange={setSearchTerm}
          />
        </Box>
        {mode === "admin" && (
          <Button
            variant="contained"
            startIcon={<Add />}
            onClick={handleOpenCreateDialog}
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

      <Box sx={{ flex: 1 }}>
        {loading ? (
          <Box sx={{ display: 'flex', justifyContent: 'center', mt: 4 }}>
            <CircularProgress size={60} sx={{ color: '#c83a0a' }} />
          </Box>
        ) : clients.length === 0 ? (
          <Box sx={{ textAlign: 'center', mt: 4, color: '#ccc' }}>
            <Typography variant="h6">Гости не найдены</Typography>
            <Typography variant="body2">Попробуйте изменить параметры поиска</Typography>
          </Box>
        ) : (
          <Grid container spacing={3} justifyContent="center">
            {clients.map(client => (
              <Grid item key={client.id}>
                <ResidentCard
                  client={client}
                  onEdit={() => handleOpenEditDialog(client)}
                  onDelete={() => {
                    setClientToDelete(client);
                    setDeleteDialogOpen(true);
                  }}
                />
              </Grid>
            ))}
          </Grid>
        )}
      </Box>

      {/* Серверная пагинация */}
      {!loading && (
        <SimplePagination
          page={pagination.page}
          hasNext={pagination.hasNext}
          hasPrev={pagination.page > 1}
          onPageChange={handlePageChange}
          sx={{ mt: 2 }}
        />
      )}

      <ResidentDialog
        open={openDialog}
        onClose={handleCloseDialog}
        resident={currentClient}
        onSave={() => {
          fetchClients();
          handleCloseDialog();
        }}
      />

      <DeleteConfirmationDialog
        open={deleteDialogOpen}
        onClose={() => setDeleteDialogOpen(false)}
        onConfirm={() => handleDelete(clientToDelete?.id)}
        title="Удаление гостя"
        content={`Вы уверены, что хотите удалить гостя ${capitalize(clientToDelete?.fio)}? Это действие нельзя отменить.`}
      />
    </Box>
  );
}
