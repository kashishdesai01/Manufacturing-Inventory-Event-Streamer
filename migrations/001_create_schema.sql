CREATE TABLE parts (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    sku VARCHAR NOT NULL UNIQUE,
    name VARCHAR NOT NULL,
    unit_cost DECIMAL(12,4) NOT NULL,
    unit_of_measure VARCHAR NOT NULL,
    created_at TIMESTAMPTZ DEFAULT NOW(),
    updated_at TIMESTAMPTZ DEFAULT NOW()
);

CREATE TABLE bom_items (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    parent_sku VARCHAR NOT NULL REFERENCES parts(sku),
    component_sku VARCHAR NOT NULL REFERENCES parts(sku),
    quantity DECIMAL(10,4) NOT NULL
);
CREATE INDEX idx_bom_parent_sku ON bom_items(parent_sku);

CREATE TABLE inventory_events (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    event_type VARCHAR NOT NULL,
    sku VARCHAR NOT NULL,
    quantity_delta DECIMAL(10,4) NOT NULL,
    unit_cost_snapshot DECIMAL(12,4) NOT NULL,
    reference_doc VARCHAR,
    occurred_at TIMESTAMPTZ NOT NULL,
    kafka_offset BIGINT
);
CREATE INDEX idx_inv_events_sku ON inventory_events(sku);

CREATE TABLE inventory_read_models (
    sku VARCHAR PRIMARY KEY,
    quantity_on_hand DECIMAL(10,4) DEFAULT 0.0,
    total_value DECIMAL(12,4) DEFAULT 0.0,
    last_event_id UUID,
    updated_at TIMESTAMPTZ DEFAULT NOW()
);
