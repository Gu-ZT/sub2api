-- Add Ciallo benchmark mode and full raw_output storage to Pelican tables.

ALTER TABLE pelican_group_configs
    ADD COLUMN IF NOT EXISTS mode VARCHAR(32) NOT NULL DEFAULT 'pelican';

ALTER TABLE pelican_test_results
    ADD COLUMN IF NOT EXISTS mode VARCHAR(32) NOT NULL DEFAULT 'pelican';

ALTER TABLE pelican_test_results
    ADD COLUMN IF NOT EXISTS raw_output TEXT NOT NULL DEFAULT '';
