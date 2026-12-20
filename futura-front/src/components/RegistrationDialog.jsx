import { useState } from 'react';
import { Alert, Button, Dialog, DialogContent, DialogTitle, Stack, TextField } from '@mui/material';
import axios from 'axios';
import { useSession } from '../session';
import { API_URL, apiError } from '../utils/utils';

export default function RegistrationDialog({ event, onClose, onChange }) {
  const { isAdmin } = useSession();
  const [query, setQuery] = useState('');
  const [guests, setGuests] = useState([]);
  const [code, setCode] = useState('');
  const [busy, setBusy] = useState(false);
  const [notice, setNotice] = useState(null);
  const path = API_URL + 'events/' + event.id;
  const canRegister = event.registration_open && Date.parse(event.date_start) > Date.now();

  async function run(operation) {
    setBusy(true);
    setNotice(null);
    try {
      const message = await operation();
      if (message) setNotice({ severity: 'success', message });
    } catch (error) {
      setNotice({ severity: 'error', message: apiError(error) });
    } finally {
      setBusy(false);
    }
  }

  function search(e) {
    e.preventDefault();
    run(async () => {
      const { data } = await axios.get(API_URL + 'residents/get_residents_by_filters', {
        params: { fio: query.trim(), limit: 8 },
      });
      setGuests(data);
      if (!data.length) setNotice({ severity: 'info', message: 'Гости не найдены' });
    });
  }

  function register(guest) {
    run(async () => {
      const { data } = await axios.post(path + '/registrations', null, {
        params: { resident_id: guest.id },
      });
      setCode(data.code);
      setGuests([]);
      return guest.fio + ' записан. Сохраните код пропуска перед закрытием окна.';
    });
  }

  function processPass(admit) {
    run(async () => {
      const url = API_URL + 'passes/' + encodeURIComponent(code.trim());
      if (admit) await axios.post(url + '/check-in');
      else await axios.delete(url);
      return admit ? 'Вход отмечен' : 'Запись отменена';
    });
  }

  return (
    <Dialog open onClose={busy ? undefined : onClose} fullWidth maxWidth="sm">
      <DialogTitle>{event.name} · {event.location_name}</DialogTitle>
      <DialogContent>
        <Stack spacing={2} sx={{ pt: 1 }}>
          {canRegister ? (
            <Stack component="form" direction="row" spacing={1} onSubmit={search}>
              <TextField fullWidth size="small" label="ФИО гостя" value={query}
                onChange={e => setQuery(e.target.value)} />
              <Button type="submit" disabled={busy}>Найти</Button>
            </Stack>
          ) : <Alert severity="info">Регистрация закрыта</Alert>}
          {guests.map(guest => (
            <Button key={guest.id} disabled={busy} onClick={() => register(guest)}>
              Записать · {guest.fio} (ID {guest.id})
            </Button>
          ))}
          {notice && <Alert severity={notice.severity}>{notice.message}</Alert>}
          <TextField label="Код пропуска" value={code} onChange={e => setCode(e.target.value)}
            helperText="Вход можно отметить в день события по Москве." />
          <Stack direction="row" spacing={1}>
            <Button disabled={!code.trim() || busy} onClick={() => processPass(true)}>Отметить вход</Button>
            <Button disabled={!code.trim() || busy} onClick={() => processPass(false)}>Отменить запись</Button>
          </Stack>
          {isAdmin && Date.parse(event.date_start) > Date.now() && (
            <Button color="error" disabled={busy} onClick={() => {
              if (window.confirm('Отменить мероприятие и все активные записи?')) {
                run(async () => {
                  await axios.post(path + '/cancel');
                  onClose();
                  onChange();
                });
              }
            }}>Отменить мероприятие</Button>
          )}
          <Button onClick={onClose} disabled={busy}>Закрыть</Button>
        </Stack>
      </DialogContent>
    </Dialog>
  );
}
