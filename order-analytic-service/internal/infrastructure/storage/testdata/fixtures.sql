-- One buyer and pickup point. Orders 1 and 4 completed, 2 cancelled, 3 still open.
INSERT INTO orders (id,user_id,pickup_point_id,warehouse_id,status_id,total_amount,created_at,completed_at)
SELECT md5(i::text)::uuid, md5('buyer')::uuid, md5('point')::uuid, md5('wh')::uuid,
       status, amount, ts, CASE WHEN status IN (4,5) THEN ts + interval '2 hours' END
FROM (VALUES (1,4,500,'2026-01-01 10:00Z'::timestamptz),(2,5,900,'2026-01-01 11:00Z'),
             (3,1,300,'2026-01-01 12:00Z'),(4,4,150,'2026-01-03 10:00Z')) f(i,status,amount,ts);

INSERT INTO order_items (id,order_id,variant_id,article,quantity,price,position)
SELECT gen_random_uuid(),md5(i::text)::uuid,v,md5('article'||v)::uuid,n,price,v-1
FROM (VALUES (1,1,2,100),(1,2,1,300),(2,1,1,900),(3,1,1,300),(4,1,1,150)) f(i,v,n,price);

INSERT INTO order_status_events (order_id,to_status_id,source,event_id,status_version,occurred_at)
SELECT id,2,'payment_kafka',gen_random_uuid(),2,created_at + interval '1 hour'
FROM orders WHERE status_id=4;
