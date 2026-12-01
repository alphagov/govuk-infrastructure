CREATE TABLE ${hubble_export_workloads_table_name} WITH(
  format = 'PARQUET',
  write_compression = 'SNAPPY',
  external_location = 's3://${hubble_log_s3_bucket_name}/results/network-mapping/${hubble_export_workloads_table_name}/'
) AS
WITH all_workloads AS (
    SELECT
        json_extract_scalar(workload, '$.kind') AS kind,
        json_extract_scalar(workload, '$.name') AS name
    FROM ${hubble_export_new_traces_table_name}
    CROSS JOIN UNNEST(
        ARRAY[
            json_extract(flow, '$.source.workloads[0]'),
            json_extract(flow, '$.destination.workloads[0]')
        ]
    ) AS t(workload)
    WHERE workload IS NOT NULL
    GROUP BY 1, 2
)
SELECT
    CONCAT(kind, '/', name) AS workload,
    kind,
    name
FROM all_workloads
WHERE kind IS NOT NULL
  AND name IS NOT NULL
;
