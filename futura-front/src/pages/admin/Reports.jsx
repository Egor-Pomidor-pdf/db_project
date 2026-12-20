import { useEffect, useState } from 'react';
import { Alert, Box, Button, Paper, Stack, Table, TableBody, TableCell, TableContainer,
  TableHead, TableRow, TextField, MenuItem, Typography } from '@mui/material';
import { useOutletContext } from 'react-router-dom';
import axios from 'axios';
import dayjs from 'dayjs';
import { API_URL, apiError } from '../../utils/utils';

const reports = ['Расписание', 'Дни без смен', 'Нагрузка выше порога', 'Свободные места',
  'Неявки', 'Вернувшиеся гости', 'Явка по месяцам', 'Рейтинг сотрудников', 'Аудит изменений'];
const labels = {
  id: 'ID', employer_id: 'Сотрудник', work_date: 'Дата', number_work: 'Смена', location_id: 'Точка',
  location_name: 'Площадка', fio: 'ФИО', work_type: 'Должность', missing_date: 'Дата', shifts: 'Смены',
  name: 'Событие', date_start: 'Начало', available: 'Места', event_id: 'Событие №', resident_id: 'Гость №',
  latest: 'Последний визит', visits: 'Посещения', month: 'Месяц', capacity: 'Вместимость',
  booked: 'Записались', rate: 'Явка, %', change_pp: 'Изменение, п. п.', refreshed_at: 'Обновлено',
  position: 'Место', share: 'Доля, %', delta: 'Разница смен', entity: 'Таблица', operation: 'Действие',
  entity_id: 'Запись', changed_at: 'Время', actor_id: 'Автор', db_actor: 'Роль',
  before_data: 'До', after_data: 'После',
};

function cell(value) {
  if (value == null) return '—';
  if (typeof value === 'object') return <details><summary>JSON</summary><pre>{JSON.stringify(value, null, 2)}</pre></details>;
  if (/^\d{4}-\d\d-\d\dT/.test(value)) return new Date(value).toLocaleString('ru-RU', { timeZone: 'Europe/Moscow' });
  return String(value);
}

function period(number) {
  const day = dayjs(new Date().toLocaleDateString('sv-SE', { timeZone: 'Europe/Moscow' }));
  const start = number >= 7 ? day.subtract(1, 'year').startOf('month')
    : day.subtract(number === 6 ? 21 : number === 5 ? 365 : 7, 'day');
  const end = number >= 7 ? day.add(2, 'month').startOf('month') : day.add(15, 'day');
  return { start: start.format('YYYY-MM-DD'), finish: end.format('YYYY-MM-DD'), threshold: 0 };
}

export default function Reports() {
  const { currentLocationId, currentLocation, handleNotification } = useOutletContext();
  const [number, select] = useState(7);
  const [filters, setFilters] = useState(() => period(7));
  const [page, setPage] = useState(1);
  const [version, reload] = useState(0);
  const [rows, setRows] = useState(null);
  const [error, setError] = useState('');
  const [refreshing, setRefreshing] = useState(false);
  const audit = number === 9;
  const monthly = number === 7 || number === 8;

  useEffect(() => { setPage(1); }, [currentLocationId]);

  useEffect(() => {
    const controller = new AbortController();
    setRows(null);
    setError('');
    const params = { page, limit: 25 };
    if (!audit) Object.assign(params, filters, { location: currentLocationId });
    axios.get(API_URL + (audit ? 'audit' : 'reports/' + number), { params, signal: controller.signal })
      .then(({ data }) => setRows(data))
      .catch(err => {
        if (!axios.isCancel(err)) setError(apiError(err, 'Проверьте период отчёта'));
      });
    return () => controller.abort();
  }, [audit, number, filters, currentLocationId, page, version]);

  async function refresh() {
    setRefreshing(true);
    try {
      await axios.post(API_URL + 'reports/refresh');
      reload(v => v + 1);
    } catch (err) {
      handleNotification(apiError(err), 'error');
    } finally {
      setRefreshing(false);
    }
  }

  const keys = Object.keys(rows?.[0] ?? {});
  return (
    <Box sx={{ maxWidth: 1300, mx: 'auto', color: 'white' }}>
      <Typography variant="h4" sx={{ mb: 3 }}>{audit ? 'Аудит всех площадок' : 'Отчёты · ' + currentLocation}</Typography>
      <Paper sx={{ p: 2 }}>
        <Stack direction="row" flexWrap="wrap" gap={2}>
          <TextField select size="small" label="Отчёт" value={number} sx={{ minWidth: 250 }}
            onChange={e => { select(e.target.value); setFilters(period(e.target.value)); setPage(1); }}>
            {reports.map((name, i) => <MenuItem key={name} value={i + 1}>{i < 8 ? 'Q' + (i + 1) + ' · ' : ''}{name}</MenuItem>)}
          </TextField>
          {!audit && ['start', 'finish'].map(key => (
            <TextField key={key} type={monthly ? 'month' : 'date'} size="small"
              label={key === 'start' ? 'С' : 'До (не включая)'} InputLabelProps={{ shrink: true }}
              value={monthly ? filters[key].slice(0, 7) : filters[key]}
              onChange={e => {
                if (!e.target.value) return;
                setFilters({ ...filters, [key]: e.target.value + (monthly ? '-01' : '') });
                setPage(1);
              }} />
          ))}
          {number === 3 && <TextField size="small" label="Больше смен, чем" type="number"
            inputProps={{ min: 0 }} value={filters.threshold} onChange={e => {
              setFilters({ ...filters, threshold: Number(e.target.value) });
              setPage(1);
            }} />}
          {number === 7 && <Button disabled={refreshing} onClick={refresh}>Обновить сводку</Button>}
        </Stack>
        <Box sx={{ my: 2 }}>
          {error ? <Alert severity="error">{error}</Alert> : !rows ? 'Загрузка…' : !rows.length ? 'Нет записей' :
            <TableContainer>
              <Table size="small" sx={{ whiteSpace: 'nowrap' }}>
                <TableHead><TableRow>{keys.map(key => <TableCell key={key}>{labels[key] || key}</TableCell>)}</TableRow></TableHead>
                <TableBody>{rows.map((row, i) => (
                  <TableRow key={i}>{keys.map(key => <TableCell key={key}>{cell(row[key])}</TableCell>)}</TableRow>
                ))}</TableBody>
              </Table>
            </TableContainer>}
        </Box>
        <Button disabled={page === 1} onClick={() => setPage(page - 1)}>Назад</Button>
        {page}
        <Button disabled={rows?.length !== 25} onClick={() => setPage(page + 1)}>Далее</Button>
      </Paper>
    </Box>
  );
}
