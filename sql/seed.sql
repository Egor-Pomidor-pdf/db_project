SET LOCAL TIME ZONE 'Europe/Moscow';
INSERT INTO location(id,name,address,description)
 SELECT -i,'Точка '||i,'Москва, Лесная, '||i,'Демо' FROM generate_series(1,10) i;
INSERT INTO employer(id,email,hashed_password,is_admin,fio,work_type,location_id)
 SELECT -i,'staff'||i||'@example.com','!',false,
 (ARRAY['Алексей','Денис','Антон','Иван','Сергей'])[1+i%5]||' Орлов '||i,
 (ARRAY['бармен','менеджер','хостес'])[1+i%3],-1-(i-1)%10 FROM generate_series(1,200) i;
INSERT INTO residents(id,fio,discount_value)
 SELECT -i,'Гость '||i,(i%5)*5 FROM generate_series(1,500) i;
INSERT INTO cards(title,description,exp,location_id)
 SELECT 'Правила работы '||i,'Порядок открытия смены','pdf',-i FROM generate_series(1,10) i;
INSERT INTO workdays(employer_id,location_id,work_date,number_work)
 SELECT -1-i%200,-1-i%10,CAST(:day AS date)+7-i/200,1+(i/200)%2
 FROM generate_series(0,600*:scale-1) i;
INSERT INTO events(id,name,description,date_start,location_id,capacity,registration_open,cancelled_at)
 SELECT -i,(ARRAY['Квиз','Лекция','Концерт'])[1+i%3]||' '||i,'Встреча гостей',
 CAST(:day AS date)+14-((i-1)/10*7)%365+time '19:00',-1-(i-1)%10,6,
 i%17<>0 AND (i-1)/10*7%365<=14,
 CASE WHEN i%17=0 THEN CAST(:day AS date)-400 END
 FROM generate_series(1,100*:scale) i;
-- Historical import, invisible outside this transaction.
ALTER TABLE event_registrations DISABLE TRIGGER enforce_registration;
INSERT INTO event_registrations(id,event_id,resident_id,registered_by,registered_at,cancelled_at)
 -- Keep one regular visitor per location, so Q6 has returning guests at scale 1.
 SELECT (-e.id)*10+j,e.id,CASE WHEN j=1 THEN e.location_id ELSE -11-((-e.id*7+j)%490) END,e.location_id,
 e.date_start-interval '5 days',CASE WHEN j=6 THEN e.date_start-interval '1 day' END
 FROM events e CROSS JOIN generate_series(1,6) j
 WHERE e.id<0 AND e.cancelled_at IS NULL AND e.id%13<>0 AND j<=1+(-e.id)%6;
ALTER TABLE event_registrations ENABLE TRIGGER enforce_registration;
INSERT INTO event_passes(registration_id,code,issued_at,checked_in_at,checked_by)
 SELECT r.id,md5('fixture'||r.id)::uuid,r.registered_at,
 CASE WHEN r.cancelled_at IS NULL AND e.date_start<CAST(:day AS date) AND r.id%4<>0 THEN e.date_start END,
 CASE WHEN r.cancelled_at IS NULL AND e.date_start<CAST(:day AS date) AND r.id%4<>0 THEN r.registered_by END
 FROM event_registrations r JOIN events e ON e.id=r.event_id WHERE r.event_id<0;
SELECT refresh_attendance();
