// src/components/SimplePagination.jsx
import { Box, Button } from '@mui/material';
import { ChevronLeft, ChevronRight } from '@mui/icons-material';

/**
 * Простая пагинация с кнопками "Назад/Далее" (без знания total)
 * 
 * @param {number} page - текущая страница
 * @param {boolean} hasNext - есть ли следующая страница
 * @param {boolean} hasPrev - есть ли предыдущая страница
 * @param {function} onPageChange - callback при смене страницы (event, newPage)
 * @param {object} sx - дополнительные стили
 */
export default function SimplePagination({ 
  page, 
  hasNext,
  hasPrev = true,  // по умолчанию true (можно вернуться назад)
  onPageChange,
  sx = {}
}) {
  // Не показываем пагинацию, если на первой странице и нет следующей
  if (page === 1 && !hasNext) {
    return null;
  }

  return (
    <Box sx={{ 
      py: 2,
      display: 'flex',
      justifyContent: 'center',
      alignItems: 'center',
      gap: 2,
      ...sx
    }}>
      {/* Кнопка "Назад" */}
      <Button
        disabled={!hasPrev || page === 1}
        onClick={() => onPageChange(null, page - 1)}
        startIcon={<ChevronLeft />}
        variant="outlined"
        sx={{
          color: 'white',
          borderColor: 'white',
          '&:hover': {
            borderColor: '#c83a0a',
            backgroundColor: 'rgba(200, 58, 10, 0.1)',
          },
          '&.Mui-disabled': {
            borderColor: '#666',
            color: '#666',
          }
        }}
      >
        Назад
      </Button>
      
      {/* Индикатор текущей страницы */}
      <Box sx={{ 
        px: 3, 
        py: 1, 
        bgcolor: 'rgba(200, 58, 10, 0.2)', 
        borderRadius: 1,
        border: '1px solid #c83a0a',
        color: 'white',
        fontWeight: 'bold',
        minWidth: '80px',
        textAlign: 'center'
      }}>
        Стр. {page}
      </Box>
      
      {/* Кнопка "Далее" */}
      <Button
        disabled={!hasNext}
        onClick={() => onPageChange(null, page + 1)}
        endIcon={<ChevronRight />}
        variant="contained"
        sx={{
          bgcolor: '#c83a0a',
          '&:hover': {
            bgcolor: '#e04b1a',
          },
          '&.Mui-disabled': {
            bgcolor: '#666',
            color: '#999',
          }
        }}
      >
        Далее
      </Button>
    </Box>
  );
}
