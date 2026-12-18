CREATE TABLE ${hubble_export_destination_names_table_name} WITH(
  format = 'PARQUET',
  write_compression = 'SNAPPY',
  external_location = 's3://${hubble_log_s3_bucket_name}/results/network-mapping/${hubble_export_destination_names_table_name}/'
) AS
WITH all_workloads AS (
    SELECT DISTINCT
        kind,
        name,
        workload
    FROM ${hubble_export_workloads_table_name}
),
raw_traces AS (
    SELECT
        json_extract_scalar(flow, '$.source.workloads[0].kind') AS src_kind,
        json_extract_scalar(flow, '$.source.workloads[0].name') AS src_name,
        json_extract(flow, '$.destination_names') AS destination_names
    FROM ${hubble_export_new_traces_table_name}
    WHERE flow LIKE '%destination_names%'
      AND json_extract_scalar(flow, '$.destination.identity_name') IS DISTINCT FROM 'cluster-local'
),
matched_traces AS (
    SELECT DISTINCT
        w.kind,
        w.name,
        w.workload,
        t.destination_names
    FROM all_workloads AS w
    LEFT JOIN raw_traces AS t
        ON w.name = t.src_name
        AND w.kind = t.src_kind
)
SELECT DISTINCT
    m.kind,
    m.name,
    m.workload,
    u.destination_name
FROM matched_traces AS m
CROSS JOIN UNNEST(
    CAST(m.destination_names AS ARRAY(varchar))
) AS u(destination_name);
