-- Only fill SQL NULLs on the generated profiles, including older demo imports.
-- Staff cycle through 10 locations. A stride of 21 leaves one missing birthday
-- and one missing phone or description at each location, on different people.
WITH staff AS (
    SELECT i,
        CASE WHEN i % 21 <> 10 THEN
            -- Spread birthdays across the year, starting on the demo day.
            (CAST(:day AS date) - ((i - 1) * 79 % 365)
             - make_interval(years => 22 + i * 7 % 23))::date
        END AS birthday,
        CASE WHEN i % 42 <> 11 THEN
            json_build_array('+7 (000) 555-' || to_char(i / 100, 'FM00')
                             || '-' || to_char(i % 100, 'FM00'))
        END AS phone,
        CASE WHEN i % 42 <> 32 THEN
            -- Same role order as in seed.sql, two descriptions per role.
            (ARRAY[
                'Готовит сезонные коктейли и ведёт учёт сиропов.',
                'Составляет график смен и помогает стажёрам.',
                'Встречает гостей и ведёт список бронирований.',
                'Отвечает за открытие бара и проверку инвентаря.',
                'Координирует команду во время концертов.',
                'Помогает гостям выбрать столик и записаться на мероприятия.'
            ])[1 + i % 6]
        END AS bio
    FROM generate_series(1, 200) i
)
UPDATE employer e
SET date_of_birth = coalesce(e.date_of_birth, s.birthday),
    contacts = coalesce(e.contacts, s.phone),
    description = coalesce(e.description, s.bio)
FROM staff s
WHERE e.id = -s.i
  AND ((e.date_of_birth IS NULL AND s.birthday IS NOT NULL)
    OR (e.contacts IS NULL AND s.phone IS NOT NULL)
    OR (e.description IS NULL AND s.bio IS NOT NULL));

UPDATE residents r
SET description =
    (ARRAY['Часто приходит на квизы.', 'Посещает лекции.', 'Любит живую музыку.',
           'Приходит с друзьями по выходным.', 'Следит за новыми мероприятиями.'])[1 + i % 5]
    || ' ' ||
    (ARRAY['Предпочитает столик у окна.', 'Обычно бронирует на двоих.',
           'Просит место подальше от сцены.', 'Выбирает места у барной стойки.'])[1 + i % 4]
FROM generate_series(1, 500) i
WHERE r.id = -i AND r.description IS NULL AND i % 20 <> 0;
