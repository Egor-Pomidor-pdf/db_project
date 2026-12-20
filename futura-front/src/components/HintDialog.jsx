import React from 'react';
import {
  Dialog,
  DialogContent,
  DialogTitle,
  IconButton,
  Typography,
  Box
} from '@mui/material';
import { Close, HelpOutline } from '@mui/icons-material';

const HintDialog = ({ open, onClose, title, content }) => {
  return (
    <Dialog
      open={open}
      onClose={onClose}
      maxWidth="sm"
      fullWidth
      PaperProps={{
        sx: {
          backgroundColor: 'rgba(30, 30, 30, 0.95)',
          border: '1px solid #c83a0a',
          borderRadius: '12px',
          backdropFilter: 'blur(10px)'
        }
      }}
    >
      <DialogTitle sx={{ 
        color: '#c83a0a', 
        textAlign: 'center',
        borderBottom: '1px solid rgba(255, 255, 255, 0.1)',
        pb: 2,
        position: 'relative'
      }}>
        {title}
        <IconButton
          onClick={onClose}
          sx={{
            position: 'absolute',
            right: 8,
            top: 8,
            color: '#ffffff',
            '&:hover': {
              color: '#c83a0a'
            }
          }}
        >
          <Close />
        </IconButton>
      </DialogTitle>
      
      <DialogContent sx={{ p: 3 }}>
        <Typography 
          sx={{ 
            color: '#ffffff', 
            textAlign: 'center',
            lineHeight: 1.6,
            fontSize: '1.1rem'
          }}
        >
          {content}
        </Typography>
      </DialogContent>
    </Dialog>
  );
};

export default HintDialog;