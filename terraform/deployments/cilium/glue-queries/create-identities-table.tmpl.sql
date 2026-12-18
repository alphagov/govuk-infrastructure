CREATE TABLE ${hubble_export_identities_table_name} WITH(
  format = 'PARQUET',
  write_compression = 'SNAPPY',
  external_location = 's3://${hubble_log_s3_bucket_name}/results/network-mapping/${hubble_export_identities_table_name}/'
) AS
WITH parsed_flows AS (
    SELECT
        CAST(
            json_parse(flow) AS ROW(
                source ROW(
                    identity VARCHAR,
                    identity_name VARCHAR,
                    workloads ARRAY(ROW(kind VARCHAR, name VARCHAR))
                ),
                destination ROW(
                    identity VARCHAR,
                    identity_name VARCHAR,
                    workloads ARRAY(ROW(kind VARCHAR, name VARCHAR))
                )
            )
        ) AS f
    FROM ${hubble_export_new_traces_table_name}
    WHERE flow LIKE '%"workloads":%'
)
SELECT DISTINCT
    endpoint.identity,
    endpoint.identity_name,
    -- Note native Athena arrays are 1 indexed
    endpoint.workloads[1].kind AS kind,
    endpoint.workloads[1].name AS name,
    CONCAT(endpoint.workloads[1].kind, '/', endpoint.workloads[1].name) AS workload
FROM parsed_flows
CROSS JOIN UNNEST(ARRAY[f.destination, f.source]) AS t(endpoint)
-- In Athena cardinality is used to get array length - https://docs.aws.amazon.com/athena/latest/ug/finding-lengths.html
WHERE cardinality(endpoint.workloads) > 0;
