CREATE TABLE IF NOT EXISTS events (
    event_id UUID,
    timestamp DateTime64(3),
    event_name LowCardinality(String),
    tenant_id UUID,
    advertiser_id UUID,
    campaign_id UUID,
    ad_group_id UUID,
    creative_id UUID,
    publisher_id UUID,
    placement_id UUID,
    property_id UUID,
    request_id UUID,
    user_key String,
    country LowCardinality(String),
    region LowCardinality(String),
    device_type LowCardinality(String),
    os LowCardinality(String),
    browser LowCardinality(String),
    format LowCardinality(String),
    cost Decimal(18,4),
    revenue Decimal(18,4),
    fraud_score Float32,
    fraud_status LowCardinality(String), -- VALID, SUSPICIOUS, REJECTED
    metadata String
) ENGINE = MergeTree()
PARTITION BY toYYYYMM(timestamp)
ORDER BY (tenant_id, event_name, timestamp, campaign_id, publisher_id);
