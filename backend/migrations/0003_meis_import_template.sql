-- Seed built-in MEIS Sales Report import template (ID 2).

INSERT OR IGNORE INTO import_templates (id, template_name, source_type, header_row_index, data_start_row_index)
VALUES (2, 'MEIS Sales Report', 'erp_sales_report', 1, 2);

INSERT INTO import_template_mappings (template_id, source_column, target_field, is_required)
SELECT v.tpl_id, v.src_col, v.tgt_field, v.req
FROM (
    SELECT 2 AS tpl_id, 'Invno' AS src_col, 'invoice_number' AS tgt_field, 1 AS req UNION ALL
    SELECT 2, 'IO_DATE', 'invoice_date', 1 UNION ALL
    SELECT 2, 'cust_cde', 'customer_code', 1 UNION ALL
    SELECT 2, 'cust_name', 'customer_name', 0 UNION ALL
    SELECT 2, 'prod_cust_no', 'part_code', 1 UNION ALL
    SELECT 2, 'prod_name_ko', 'part_name', 0 UNION ALL
    SELECT 2, 'tariff_code', 'hsn_code', 0 UNION ALL
    SELECT 2, 'io_qty', 'quantity', 1 UNION ALL
    SELECT 2, 'rate_pre_unit', 'rate_pre_unit', 1 UNION ALL
    SELECT 2, 'ASSESSABLE_VALUE', 'assessable_value', 0 UNION ALL
    SELECT 2, 'CGST_RATE', 'cgst_rate', 0 UNION ALL
    SELECT 2, 'SGST_RATE', 'sgst_rate', 0 UNION ALL
    SELECT 2, 'IGST_RATE', 'igst_rate', 0
) AS v
WHERE NOT EXISTS (
    SELECT 1 FROM import_template_mappings m
    WHERE m.template_id = v.tpl_id AND m.target_field = v.tgt_field
)
AND EXISTS (
    SELECT 1 FROM import_templates t
    WHERE t.id = v.tpl_id AND t.template_name = 'MEIS Sales Report'
);
