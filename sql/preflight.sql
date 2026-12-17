SELECT array_agg(id) FROM employer GROUP BY lower(trim(email)) HAVING count(*)>1;
SELECT id FROM residents WHERE discount_value NOT BETWEEN 0 AND 100;
SELECT id FROM workdays WHERE number_work IS NULL OR number_work<1;
SELECT array_agg(id) FROM workdays GROUP BY employer_id,work_date,number_work HAVING count(*)>1;
SELECT id FROM employer WHERE is_admin IS NULL;
