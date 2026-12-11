CREATE TABLE ${hubble_export_destination_workloads_table_name} WITH(
  format = 'PARQUET',
  write_compression = 'SNAPPY',
  external_location = 's3://${hubble_log_s3_bucket_name}/results/network-mapping/${hubble_export_destination_workloads_table_name}/'
) AS
WITH all_workloads AS (
    SELECT DISTINCT
        kind AS src_kind,
        name AS src_name,
        workload AS src_workload
    FROM ${hubble_export_workloads_table_name}
),
raw_traces AS (
    SELECT DISTINCT
        json_extract_scalar(flow, '$.source.identity') AS src_identity,
        json_extract_scalar(flow, '$.source.namespace') AS src_namespace,
        json_extract_scalar(flow, '$.destination.identity') AS dst_identity,
        json_extract_scalar(flow, '$.destination.namespace') AS dst_namespace,
        json_extract_scalar(flow, '$.destination.pod_name') AS dst_pod,
        CASE
            WHEN json_extract(flow, '$.l4.tcp') IS NOT NULL THEN 'tcp'
            WHEN json_extract(flow, '$.l4.udp') IS NOT NULL THEN 'udp'
        END AS protocol,
        COALESCE(
            json_extract_scalar(flow, '$.l4.tcp.destination_port'),
            json_extract_scalar(flow, '$.l4.udp.destination_port')
        ) AS dst_port
    FROM ${hubble_export_new_traces_table_name}
    WHERE
        json_extract_scalar(flow, '$.source.identity_name') = 'cluster-local' 
        AND json_extract_scalar(flow, '$.destination.identity_name') = 'cluster-local'
),
identities AS (
    SELECT
        identity,
        kind,
        name,
        workload
    FROM ${hubble_export_identities_table_name}
),
enriched_traces AS (
    SELECT
        src.identity AS src_identity,
        src.kind AS src_kind,
        src.name AS src_name,
        src.workload AS src_workload,
        t.src_namespace AS src_namespace,
        dst.identity AS dst_identity,
        COALESCE(dst.kind, 'Pod') AS dst_kind,
        COALESCE(dst.name, t.dst_pod) AS dst_name,
        CONCAT(
            COALESCE(dst.kind, 'Pod'),
            '/',
            COALESCE(dst.name, t.dst_pod)
        ) AS dst_workload,
        t.protocol,
        t.dst_port,
        t.dst_namespace AS dst_namespace
    FROM raw_traces AS t
    LEFT JOIN identities AS src
        ON t.src_identity = src.identity
    LEFT JOIN identities AS dst
        ON t.dst_identity = dst.identity
)
SELECT DISTINCT
    w.src_kind,
    w.src_name,
    w.src_workload,
    t.src_namespace,
    t.dst_kind,
    t.dst_name,
    t.dst_workload,
    t.dst_namespace,
    t.protocol, 
    t.dst_port 
FROM all_workloads AS w
LEFT JOIN enriched_traces AS t 
    ON w.src_kind = t.src_kind 
    AND w.src_name = t.src_name
    AND w.src_workload IS NOT DISTINCT FROM t.src_workload
WHERE
    dst_workload IS NOT NULL
;
