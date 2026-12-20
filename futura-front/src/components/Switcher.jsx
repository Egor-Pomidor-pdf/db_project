import {
  Switch,
  FormControlLabel,
  Typography,
  Box,
  Tooltip,
  IconButton
} from '@mui/material';
import { styled } from '@mui/material/styles';
import HelpOutlineIcon from '@mui/icons-material/HelpOutline';

const StyledSwitch = styled(Switch)(() => ({
  width: 62,
  height: 34,
  padding: 7,
  '& .MuiSwitch-switchBase': {
    margin: 1,
    padding: 0,
    transform: 'translateX(6px)',
    '&.Mui-checked': {
      color: '#fff',
      transform: 'translateX(22px)',
      '& + .MuiSwitch-track': {
        opacity: 1,
        backgroundColor: '#c83a0a',
      },
    },
  },
  '& .MuiSwitch-thumb': {
    backgroundColor: '#333333',
    width: 32,
    height: 32,
  },
  '& .MuiSwitch-track': {
    opacity: 1,
    backgroundColor: '#555555',
    borderRadius: 20,
  },
}));

export default function LocationToggle({
  currentLocation,
  onToggle,
  isGeneralEvent,
  resource = 'материалов',
}) {
  const hintText = isGeneralEvent
    ? `Показаны все ${resource}, включая записи без площадки.`
    : `Сейчас отображаются ${resource} только для локации "${currentLocation}". Нажмите переключатель, чтобы показать все ${resource} для всех точек.`;

  return (
    <Box
      sx={{
        display: 'flex',
        alignItems: 'center',
        height: '100%',
        minHeight: '48px',
        borderRadius: '6px',
        border: '2px solid',
        borderColor: isGeneralEvent ? '#c83a0a' : '#373737',
        backgroundColor: 'transparent',
        transition: 'border-color 0.3s ease',
        px: 2,
        gap: 1.2,
        '&:hover': {
          borderColor: '#c83a0a',
        },
      }}
    >
      <FormControlLabel
        control={
          <StyledSwitch
            checked={isGeneralEvent}
            onChange={onToggle}
            sx={{ mr: 1 }}
            inputProps={{ 'aria-label': 'Переключатель общих материалов' }}
          />
        }
        label={
          <Typography
            variant="body1"
            sx={{
              color: '#c5c5c5',
              fontSize: '16px',
              whiteSpace: 'nowrap',
            }}
          >
            {isGeneralEvent ? 'Все площадки' : currentLocation}
          </Typography>
        }
        sx={{
          m: 0,
          '& .MuiFormControlLabel-label': {
            marginLeft: '8px',
          },
        }}
      />

      <Tooltip
        title={
          <Typography variant="body2" sx={{ fontSize: 12 }}>
            {hintText}
          </Typography>
        }
        arrow
        placement="top"
        // на мобилке открываем по тапу
        enterTouchDelay={0}
        leaveTouchDelay={4000}
      >
        <IconButton
          size="small"
          sx={{
            color: '#c5c5c5',
            '&:hover': { color: '#ffffff' },
            flexShrink: 0,
          }}
        >
          <HelpOutlineIcon fontSize="small" />
        </IconButton>
      </Tooltip>
    </Box>
  );
}
