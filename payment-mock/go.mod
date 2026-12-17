module github.com/Egor-Pomidor-pdf/db_project/payment-mock

go 1.25.0

require (
	github.com/Egor-Pomidor-pdf/db_project/common v0.0.0
	github.com/google/uuid v1.6.0
	github.com/segmentio/kafka-go v0.4.51
)

require (
	github.com/klauspost/compress v1.18.5 // indirect
	github.com/pierrec/lz4/v4 v4.1.26 // indirect
)

replace github.com/Egor-Pomidor-pdf/db_project/common => ../common
