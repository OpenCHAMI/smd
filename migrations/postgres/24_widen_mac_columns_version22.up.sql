/*
 * MIT License
 *
 * Copyright © 2026 OpenCHAMI a Series of LF Projects, LLC
 *
 * Permission is hereby granted, free of charge, to any person obtaining a
 * copy of this software and associated documentation files (the "Software"),
 * to deal in the Software without restriction, including without limitation
 * the rights to use, copy, modify, merge, publish, distribute, sublicense,
 * and/or sell copies of the Software, and to permit persons to whom the
 * Software is furnished to do so, subject to the following conditions:
 *
 * The above copyright notice and this permission notice shall be included
 * in all copies or substantial portions of the Software.
 *
 * THE SOFTWARE IS PROVIDED "AS IS", WITHOUT WARRANTY OF ANY KIND, EXPRESS OR
 * IMPLIED, INCLUDING BUT NOT LIMITED TO THE WARRANTIES OF MERCHANTABILITY,
 * FITNESS FOR A PARTICULAR PURPOSE AND NONINFRINGEMENT. IN NO EVENT SHALL
 * THE AUTHORS OR COPYRIGHT HOLDERS BE LIABLE FOR ANY CLAIM, DAMAGES OR
 * OTHER LIABILITY, WHETHER IN AN ACTION OF CONTRACT, TORT OR OTHERWISE,
 * ARISING FROM, OUT OF OR IN CONNECTION WITH THE SOFTWARE OR THE USE OR
 * OTHER DEALINGS IN THE SOFTWARE.
 */
-- Widen MAC address columns (and the MAC-derived comp_eth_interfaces ID) so
-- that link-layer addresses longer than 6 bytes can be stored, e.g. 20-byte
-- IP-over-InfiniBand hardware addresses (59 chars colon-separated, 40 chars
-- as an ID).  64 matches the width used for other identifiers such as uuid.
--
-- comp_endpoints.mac is referenced by the comp_endpoints_info view, which
-- must be dropped and recreated around the type change.

BEGIN;

DROP VIEW IF EXISTS comp_endpoints_info;

ALTER TABLE comp_eth_interfaces
    ALTER COLUMN id      TYPE VARCHAR(64),
    ALTER COLUMN macaddr TYPE VARCHAR(64);

ALTER TABLE rf_endpoints
    ALTER COLUMN macaddr TYPE VARCHAR(64);

ALTER TABLE comp_endpoints
    ALTER COLUMN mac TYPE VARCHAR(64);

ALTER TABLE hsn_interfaces
    ALTER COLUMN macaddr TYPE VARCHAR(64);

CREATE OR REPLACE VIEW comp_endpoints_info AS
SELECT
    comp_endpoints.id              AS  "id",
    comp_endpoints.type            AS  "type",
    comp_endpoints.domain          AS  "domain",
    comp_endpoints.redfish_type    AS  "redfish_type",
    comp_endpoints.redfish_subtype AS  "redfish_subtype",
    comp_endpoints.mac             AS  "mac",
    comp_endpoints.uuid            AS  "uuid",
    comp_endpoints.odata_id        AS  "odata_id",
    comp_endpoints.rf_endpoint_id  AS  "rf_endpoint_id",
    rf_endpoints.fqdn              AS  "rf_endpoint_fqdn",
    comp_endpoints.component_info  AS  "component_info",  -- JSON
    rf_endpoints.user              AS  "rf_endpoint_user",
    rf_endpoints.password          AS  "rf_endpoint_password",
    rf_endpoints.enabled           AS  "enabled"
FROM comp_endpoints
LEFT JOIN rf_endpoints on comp_endpoints.rf_endpoint_id = rf_endpoints.id;

-- Bump the schema version
insert into system values(0, 22, '{}'::JSON)
    on conflict(id) do update set schema_version=22;

COMMIT;
