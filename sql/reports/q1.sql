SELECT * FROM v_shift_details WHERE location_id=:location
AND work_date>=:start AND work_date<:finish
ORDER BY work_date,number_work,employer_id
