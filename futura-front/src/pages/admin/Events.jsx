// src/pages/admin/EventsPage.jsx (или src/pages/user/EventsPage.jsx)
import { useState, useEffect, useRef } from 'react';
import { useOutletContext } from 'react-router-dom';
import { Box, Typography, Button, Grid, CircularProgress } from '@mui/material';
import { Add } from '@mui/icons-material';
import axios from 'axios';

import EventCard from '../../components/EventCard';
import EventDialog from '../../components/EventDialog';
import DeleteConfirmationDialog from '../../components/DeleteConfirmationDialog';
import SimplePagination from '../../components/SimplePagination';
import Finder from '../../components/Finder';
import DateFinder from '../../components/DateFinder';
import LocationToggle from '../../components/Switcher';
import { API_URL } from '../../utils/utils';

export default function EventsPage() {
  const { handleNotification, currentLocation, currentLocationId, mode } = useOutletContext();
  const [events, setEvents] = useState([]);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState(null);
  const [openDialog, setOpenDialog] = useState(false);
  const [currentEvent, setCurrentEvent] = useState(null);
  const [searchTerm, setSearchTerm] = useState('');
  const [dateFilter, setDateFilter] = useState('');
  const [isGeneralEvent, setIsGeneralEvent] = useState(false);
  const [deleteDialogOpen, setDeleteDialogOpen] = useState(false);
  const [eventToDelete, setEventToDelete] = useState(null);
  
  const abortControllerRef = useRef(null);
  const fetchTimeoutRef = useRef(null);
  
  // Пагинация с hasNext
  const [pagination, setPagination] = useState({
    page: 1,
    limit: 10,
    hasNext: false
  });


  const fetchEvents = async () => {
    if (abortControllerRef.current) {
      abortControllerRef.current.abort();
    }

    abortControllerRef.current = new AbortController();

    try {
      setLoading(true);
      const locationId = isGeneralEvent ? null : currentLocationId || null;

      const params = {
        page: pagination.page,
        limit: pagination.limit,
        location_id: locationId
      };

      if (searchTerm && searchTerm.trim() !== '') {
        params.name = searchTerm.trim();
      }

      if (dateFilter && dateFilter.trim() !== '') {
        params.target_date = dateFilter.trim();
      }

      const response = await axios.get(`${API_URL}events/get_events_with_filters`, {
        params,
        signal: abortControllerRef.current.signal
      });
      
      const items = response.data || [];
      setEvents(items);
      setError(null);
      
      // Определяем hasNext
      setPagination(prev => ({
        ...prev,
        hasNext: items.length === prev.limit
      }));

    } catch (err) {
      if (!axios.isCancel(err)) {
        setError(err.message);
        console.error('Ошибка загрузки событий:', err);
      }
    } finally {
      setLoading(false);
    }
  };

  const handleToggle = () => {
    setIsGeneralEvent(prev => !prev);
    setPagination(prev => ({ ...prev, page: 1 })); // Сброс на первую страницу
  };

  useEffect(() => {
    if (fetchTimeoutRef.current) {
      clearTimeout(fetchTimeoutRef.current);
    }

    fetchTimeoutRef.current = setTimeout(() => {
      fetchEvents();
    }, 300);

    return () => {
      if (fetchTimeoutRef.current) {
        clearTimeout(fetchTimeoutRef.current);
      }
      if (abortControllerRef.current) {
        abortControllerRef.current.abort();
      }
    };
  }, [currentLocation, pagination.page, isGeneralEvent, searchTerm, dateFilter]);

  // Сброс на первую страницу при изменении фильтров
  useEffect(() => {
    setPagination(prev => ({ ...prev, page: 1 }));
  }, [searchTerm, dateFilter, currentLocation]);

  const handlePageChange = (event, newPage) => {
    setPagination(prev => ({ ...prev, page: newPage }));
  };

  const handleDelete = async (id) => {
    try {
      await axios.delete(`${API_URL}events/admin/delete_event?id=${id}`);
      handleNotification('Успешно удалено!', 'success');
      fetchEvents();
    } catch (err) {
      console.error('Ошибка удаления:', err);
      handleNotification(err.response?.data?.detail || 'Ошибка при удалении!', 'error');
    }
  };

  const handleSave = () => {
    fetchEvents(); // Обновляем список после сохранения
  };

  const handleOpenCreateDialog = () => {
    setCurrentEvent(null);
    setOpenDialog(true);
  };

  const handleOpenEditDialog = (event) => {
    setCurrentEvent(event);
    setOpenDialog(true);
  };

  const handleCloseDialog = () => {
    setOpenDialog(false);
    setCurrentEvent(null);
  };

  const handleDeleteClick = (event) => {
    setEventToDelete({
      id: event.id,
      name: event.name
    });
    setDeleteDialogOpen(true);
  };

  const handleConfirmDelete = async () => {
    try {
      await handleDelete(eventToDelete.id);
      setDeleteDialogOpen(false);
    } catch (err) {
      console.error('Ошибка удаления:', err);
    }
  };

  if (error) {
    return (
      <Box sx={{ p: 3, textAlign: 'center', color: '#ffffff' }}>
        <Typography color="error">Ошибка загрузки: {error}</Typography>
        <Button
          variant="contained"
          onClick={fetchEvents}
          sx={{ 
            mt: 2, 
            width: '200px', 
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
      minHeight: '100vh',
      display: 'flex',
      flexDirection: 'column',
      position: 'relative'
    }}>
      <Typography variant="h4" sx={{ mb: 3, textAlign: 'center', color: '#ffffff' }}>
        {isGeneralEvent ? 'События' : `${currentLocation}/События`}
      </Typography>
      
      <Box sx={{ 
        mb: 4, 
        display: 'flex', 
        flexDirection: 'column', 
        alignItems: 'center', 
        gap: 2 
      }}>
        <Box sx={{ 
          display: 'flex', 
          gap: 4, 
          flexWrap: 'wrap', 
          justifyContent: 'center', 
          width: '100%', 
          maxWidth: '1200px' 
        }}>
          <Finder
            findBy={'названию'}
            value={searchTerm}
            onChange={setSearchTerm}
          />
          <DateFinder
            value={dateFilter}
            onChange={setDateFilter}
          />
          <LocationToggle 
            currentLocation={currentLocation}
            onToggle={handleToggle}
            isGeneralEvent={isGeneralEvent}
            resource='события'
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
        ) : events.length === 0 ? (
          <Box sx={{ textAlign: 'center', mt: 4, color: '#ccc' }}>
            <Typography variant="h6">События не найдены</Typography>
            <Typography variant="body2">Попробуйте изменить параметры поиска</Typography>
          </Box>
        ) : (
          <Grid container spacing={3} sx={{ justifyContent: 'center' }}>
            {events.map(event => (
              <Grid item xs={12} sm={6} md={4} key={event.id}>
                <EventCard
                  event={event}
                  onChange={fetchEvents}
                  onEdit={() => handleOpenEditDialog(event)}
                  onDelete={() => handleDeleteClick(event)}
                />
              </Grid>
            ))}
          </Grid>
        )}
      </Box>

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

      <EventDialog
        open={openDialog}
        onClose={handleCloseDialog}
        onSave={handleSave}
        event={currentEvent}
        locationId={isGeneralEvent ? null : currentLocationId}
        handleNotification={handleNotification}
      />

      <DeleteConfirmationDialog
        open={deleteDialogOpen}
        onClose={() => setDeleteDialogOpen(false)}
        onConfirm={handleConfirmDelete}
        title="Удаление события"
        content={`Вы уверены, что хотите удалить событие ${eventToDelete?.name}?`}
      />
    </Box>
  );
}
