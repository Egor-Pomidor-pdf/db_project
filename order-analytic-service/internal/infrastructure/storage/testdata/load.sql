-- $1 controls the number of synthetic orders. Only for the disposable test DB.
WITH sample AS (
    SELECT i, '2025-01-01 00:00Z'::timestamptz
               + (i * 197::bigint % 365) * interval '1 day'
               + (i * 137::bigint % 86400) * interval '1 second' AS ts,
           CASE i % 10 WHEN 0 THEN 1 WHEN 1 THEN 5 ELSE 4 END AS status
    FROM generate_series(1, $1::integer) AS i
), inserted AS (
    INSERT INTO orders (id,user_id,pickup_point_id,warehouse_id,status_id,total_amount,created_at,completed_at)
    SELECT md5('load'||i)::uuid, md5('user'||(i%997))::uuid, md5('point'||(i%53))::uuid,
           md5('warehouse')::uuid, status, 100 + i%5000, ts,
           CASE WHEN status <> 1 THEN ts + interval '12 hours' END
    FROM sample RETURNING id,total_amount
)
INSERT INTO order_items (id,order_id,variant_id,article,quantity,price,position)
SELECT md5('line'||id)::uuid,id,1,md5('article1')::uuid,1,total_amount,0 FROM inserted
