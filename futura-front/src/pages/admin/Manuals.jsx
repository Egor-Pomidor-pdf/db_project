// src/pages/admin/Manuals.jsx (или src/pages/user/Manuals.jsx)
import { useState, useEffect, useRef } from 'react';
import { useOutletContext, Link as RouterLink } from 'react-router-dom';
import {
  Box,
  Typography,
  Button,
  Grid,
  CircularProgress,
  Paper,
  IconButton,
  Collapse,
  Fade
} from '@mui/material';
import { Add, Close } from '@mui/icons-material';
import axios from 'axios';

import ManualCard from '../../components/ManualCard';
import ManualDialog from '../../components/ManualDialog';
import DeleteConfirmationDialog from '../../components/DeleteConfirmationDialog';
import SimplePagination from '../../components/SimplePagination';
import Finder from '../../components/Finder';
import LocationToggle from '../../components/Switcher';
import { API_URL } from '../../utils/utils';
import { getFlag, setFlag } from '../../utils/localFlags';

export default function Manuals() {
  const { handleNotification, currentLocation, currentLocationId, mode } = useOutletContext();

  const [manuals, setManuals] = useState([]);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState(null);

  const [openDialog, setOpenDialog] = useState(false);
  const [currentManual, setCurrentManual] = useState(null);

  const [searchTerm, setSearchTerm] = useState('');
  const [isGeneralEvent, setIsGeneralEvent] = useState(false);

  const [deleteDialogOpen, setDeleteDialogOpen] = useState(false);
  const [manualToDelete, setManualToDelete] = useState(null);

  // HERO: читаем флаг синхронно при инициализации
  const readHeroHidden = () => {
    try {
      return getFlag('manuals_hero_hidden', false);
    } catch {
      return false;
    }
  };
  const [isHeroHidden, setIsHeroHidden] = useState(readHeroHidden);

  const abortControllerRef = useRef(null);
  const fetchTimeoutRef = useRef(null);

  // Пагинация с hasNext
  const [pagination, setPagination] = useState({
    page: 1,
    limit: 10,
    hasNext: false
  });


  // Баннер не показываем админам
  const showHeroByMode = mode !== 'admin';
  const showHero = showHeroByMode && !isHeroHidden;

  const fetchManuals = async () => {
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
        params.title = searchTerm.trim();
      }

      const response = await axios.get(`${API_URL}cards/get_list_cards`, {
        params,
        signal: abortControllerRef.current.signal
      });

      const items = response.data || [];
      setManuals(items);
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
      fetchManuals();
    }, 300);

    return () => {
      if (fetchTimeoutRef.current) {
        clearTimeout(fetchTimeoutRef.current);
      }
      if (abortControllerRef.current) {
        abortControllerRef.current.abort();
      }
    };
  }, [pagination.page, currentLocation, isGeneralEvent, searchTerm]);

  // Сброс на первую страницу при изменении фильтров
  useEffect(() => {
    setPagination(prev => ({ ...prev, page: 1 }));
  }, [searchTerm, currentLocation]);

  const handlePageChange = (event, newPage) => {
    setPagination(prev => ({ ...prev, page: newPage }));
  };

  const handleDelete = async (id, expansion) => {
    try {
      await axios.delete(`${API_URL}files/manuals/${id}/delete-photo?expansion=${expansion}`);
      await axios.delete(`${API_URL}cards/admin/delete_card?id=${id}`);
      handleNotification('Методичка удалена!', 'success');
      fetchManuals();
    } catch (err) {
      console.error('Ошибка удаления:', err);
      handleNotification('Ошибка при удалении!', 'error');
    } finally {
      setDeleteDialogOpen(false);
    }
  };

  const handleOpenCreateDialog = () => {
    setCurrentManual(null);
    setOpenDialog(true);
  };

  const handleOpenEditDialog = (manual) => {
    setCurrentManual(manual);
    setOpenDialog(true);
  };

  const handleCloseDialog = () => {
    setOpenDialog(false);
    setCurrentManual(null);
  };

  const handleToggle = () => {
    setIsGeneralEvent(prev => !prev);
    setPagination(prev => ({ ...prev, page: 1 }));
  };

  const handleHideHero = () => {
    setIsHeroHidden(true);
    setFlag('manuals_hero_hidden', true);
  };

  const handleShowHero = () => {
    setIsHeroHidden(false);
    setFlag('manuals_hero_hidden', false);
  };

  if (error) {
    return (
      <Box sx={{ p: 3, textAlign: 'center', color: '#ffffff' }}>
        <Typography color="error">Ошибка загрузки: {error}</Typography>
        <Button
          variant="contained"
          onClick={fetchManuals}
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
    <Box
      sx={{
        p: 3,
        display: 'flex',
        flexDirection: 'column',
        minHeight: '100vh',
        position: 'relative'
      }}
    >
      <Typography variant="h4" sx={{ mb: 3, textAlign: 'center', color: '#ffffff' }}>
        {isGeneralEvent ? 'Методички' : `${currentLocation}/Методички`}
      </Typography>

      {/* Кнопка "Показать" — плавно появляется */}
      {showHeroByMode && (
        <Fade in={!showHero} timeout={200} unmountOnExit>
          <Box sx={{ mb: 2, display: 'flex', justifyContent: 'center', width: '100%' }}>
            <Button
              variant="outlined"
              size="small"
              onClick={handleShowHero}
              sx={{
                borderColor: '#c83a0a',
                color: '#ffffff',
                textTransform: 'none',
                '&:hover': {
                  borderColor: '#e04b1a',
                  backgroundColor: 'rgba(200,58,10,0.15)'
                }
              }}
            >
              Показать матрицу ответственности для новых сотрудников
            </Button>
          </Box>
        </Fade>
      )}

      {/* HERO-БЛОК */}
      {showHeroByMode && (
        <Box sx={{ width: '100%' }}>
          <Collapse in={showHero} timeout={350} unmountOnExit>
            <Box sx={{ width: '100%', maxWidth: 1100, mx: 'auto', mb: 4 }}>
              <Paper
                elevation={6}
                sx={{
                  p: 3,
                  width: '100%',
                  borderRadius: 3,
                  position: 'relative',
                  overflow: 'hidden',
                  background:
                    'linear-gradient(135deg, rgba(200,58,10,0.85) 0%, rgba(40,40,40,0.95) 40%, rgba(15,15,15,1) 100%)',
                  '&::before': {
                    content: '""',
                    position: 'absolute',
                    inset: '-30%',
                    background:
                      'radial-gradient(circle at 0% 0%, rgba(255,255,255,0.15) 0, transparent 55%)',
                    opacity: 0.6,
                    pointerEvents: 'none'
                  }
                }}
              >
                <IconButton
                  size="small"
                  onClick={handleHideHero}
                  sx={{
                    position: 'absolute',
                    top: 8,
                    right: 8,
                    color: 'rgba(255,255,255,0.8)',
                    '&:hover': { color: '#ffffff', backgroundColor: 'rgba(0,0,0,0.2)' }
                  }}
                >
                  <Close fontSize="small" />
                </IconButton>

                <Box
                  sx={{
                    position: 'relative',
                    zIndex: 1,
                    display: 'flex',
                    flexDirection: { xs: 'column', md: 'row' },
                    alignItems: { xs: 'flex-start', md: 'center' },
                    gap: 3
                  }}
                >
                  <Box sx={{ flex: 2 }}>
                    <Typography
                      variant="h5"
                      sx={{
                        mb: 1,
                        color: '#ffffff',
                        textTransform: 'uppercase',
                        letterSpacing: 1
                      }}
                    >
                      Матрица ответственности для команды
                    </Typography>

                    <Typography variant="body1" sx={{ mb: 2, color: 'rgba(255,255,255,0.9)' }}>
                      Это стартовая страница для тех, кто только начинает работу у нас: общие правила,
                      структура команды, ключевые процессы и ссылки на важные документы, чтобы быстро
                      войти в курс дела.
                    </Typography>

                    <Typography variant="body2" sx={{ mb: 3, color: 'rgba(255,255,255,0.75)' }}>
                      Рекомендуется сначала ознакомиться с этим материалом, а затем переходить к
                      отдельным карточкам по темам и локациям.
                    </Typography>

                    <Button
                      variant="contained"
                      component={RouterLink}
                      to="/manuals/start"
                      sx={{
                        px: 3,
                        py: 1.2,
                        borderRadius: 999,
                        fontWeight: 600,
                        bgcolor: '#ffffff',
                        color: '#1f1f1f',
                        textTransform: 'none',
                        boxShadow: '0 8px 24px rgba(0,0,0,0.35)',
                        '&:hover': {
                          bgcolor: '#f3f3f3',
                          boxShadow: '0 10px 30px rgba(0,0,0,0.45)'
                        }
                      }}
                    >
                      Перейти к основной методичке
                    </Button>
                  </Box>

                  <Box
                    sx={{
                      flex: 1,
                      alignSelf: 'stretch',
                      display: 'flex',
                      alignItems: 'center',
                      justifyContent: 'center'
                    }}
                  >
                    <Box
                      sx={{
                        width: '100%',
                        maxWidth: 260,
                        borderRadius: 3,
                        border: '1px solid rgba(255,255,255,0.15)',
                        background:
                          'linear-gradient(145deg, rgba(255,255,255,0.08), rgba(255,255,255,0.02))',
                        backdropFilter: 'blur(16px)',
                        p: 2.5
                      }}
                    >
                      <Typography
                        variant="subtitle2"
                        sx={{
                          mb: 1,
                          color: 'rgba(255,255,255,0.9)',
                          textTransform: 'uppercase',
                          letterSpacing: 0.8,
                          fontSize: 12
                        }}
                      >
                        Для новичков
                      </Typography>

                      <Typography variant="body2" sx={{ mb: 1.5, color: 'rgba(255,255,255,0.85)' }}>
                        "Просмотри матрицу ответственности от начала до конца — это твоя карта по первым дням в
                        компании."
                      </Typography>

                      <Typography variant="caption" sx={{ color: 'rgba(255,255,255,0.7)' }}>
                        После прочтения вернись сюда, чтобы открыть профильные методички по нужным темам.
                      </Typography>
                    </Box>
                  </Box>
                </Box>
              </Paper>
            </Box>
          </Collapse>
        </Box>
      )}

      {/* Поиск / фильтры / кнопка добавить */}
      <Box sx={{ mb: 4, display: 'flex', flexDirection: 'column', alignItems: 'center', gap: 2 }}>
        <Box
          sx={{
            display: 'flex',
            gap: 4,
            flexWrap: 'wrap',
            justifyContent: 'center',
            width: '100%',
            maxWidth: '1200px'
          }}
        >
          <Finder
            findBy={'названию'}
            value={searchTerm}
            onChange={setSearchTerm}
          />
          <LocationToggle
            currentLocation={currentLocation}
            onToggle={handleToggle}
            isGeneralEvent={isGeneralEvent}
            resource="рабочие материалы"
          />
        </Box>

        {mode === 'admin' && (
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

      {/* Список методичек */}
      <Box sx={{ flex: 1 }}>
        {loading ? (
          <Box sx={{ display: 'flex', justifyContent: 'center', mt: 4 }}>
            <CircularProgress size={60} sx={{ color: '#c83a0a' }} />
          </Box>
        ) : manuals.length === 0 ? (
          <Box sx={{ textAlign: 'center', mt: 4, color: '#ccc' }}>
            <Typography variant="h6">Методички не найдены</Typography>
            <Typography variant="body2">Попробуйте изменить параметры поиска</Typography>
          </Box>
        ) : (
          <Grid container spacing={3} justifyContent="center">
            {manuals.map(manual => (
              <Grid item key={manual.id}>
                <ManualCard
                  manual={manual}
                  onEdit={() => handleOpenEditDialog(manual)}
                  onDelete={() => {
                    setManualToDelete(manual);
                    setDeleteDialogOpen(true);
                  }}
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

      {/* Диалоги */}
      <ManualDialog
        open={openDialog}
        onClose={handleCloseDialog}
        manual={currentManual}
        onSave={() => {
          fetchManuals();
          handleCloseDialog();
        }}
        locationId={isGeneralEvent ? null : currentLocationId}
      />

      <DeleteConfirmationDialog
        open={deleteDialogOpen}
        onClose={() => setDeleteDialogOpen(false)}
        onConfirm={() => handleDelete(manualToDelete?.id, manualToDelete?.exp)}
        title="Удаление методички"
        content={`Вы уверены, что хотите удалить методичку "${manualToDelete?.title}"? Это действие нельзя отменить.`}
      />
    </Box>
  );
}
