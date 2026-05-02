"""
Unit tests for the Alert Correlator Flink job.
Tests the pure Python logic (parsing, windowing logic, event wrapping)
without requiring a running Flink cluster.
"""

import json
import uuid
from datetime import datetime, timezone

import pytest

from job import (
    parse_alert_event,
    wrap_event,
    Alert,
    CorrelatedGroup,
    MIN_ALERTS_FOR_INCIDENT,
    TOPIC_INCIDENT_CREATED,
)


def make_alert_event(service="checkout-api", symptom="5xx_rate_high", severity="critical"):
    """Build a synthetic Kafka event envelope matching the SignalRoom schema."""
    payload = {
        "id": str(uuid.uuid4()),
        "source": "prometheus",
        "service": service,
        "severity": severity,
        "symptom": symptom,
        "summary": f"High error rate on {service}",
        "received_at": datetime.now(timezone.utc).isoformat(),
    }
    envelope = {
        "event_id": str(uuid.uuid4()),
        "event_type": "alert.received",
        "occurred_at": datetime.now(timezone.utc).isoformat(),
        "source": "webhook",
        "payload": payload,
    }
    return json.dumps(envelope)


class TestParseAlertEvent:
    def test_valid_envelope(self):
        raw = make_alert_event()
        alert = parse_alert_event(raw)
        assert alert is not None
        assert isinstance(alert, Alert)
        assert alert.service == "checkout-api"
        assert alert.symptom == "5xx_rate_high"
        assert alert.severity == "critical"

    def test_invalid_json_returns_none(self):
        result = parse_alert_event("not valid json {{{")
        assert result is None

    def test_missing_payload_uses_defaults(self):
        envelope = json.dumps({"event_id": str(uuid.uuid4()), "payload": {}})
        alert = parse_alert_event(envelope)
        assert alert is not None
        assert alert.service == "unknown"

    def test_nested_payload_string(self):
        """payload can be a JSON string (double-encoded)."""
        payload = json.dumps({
            "id": str(uuid.uuid4()),
            "source": "grafana",
            "service": "auth-service",
            "severity": "high",
            "symptom": "latency_spike",
            "summary": "Latency elevated",
            "received_at": datetime.now(timezone.utc).isoformat(),
        })
        envelope = json.dumps({"event_id": str(uuid.uuid4()), "payload": payload})
        alert = parse_alert_event(envelope)
        assert alert is not None
        assert alert.service == "auth-service"


class TestWrapEvent:
    def test_envelope_structure(self):
        payload = {"incident_id": str(uuid.uuid4()), "service": "api"}
        event = wrap_event(TOPIC_INCIDENT_CREATED, "api", payload)
        assert event["event_type"] == TOPIC_INCIDENT_CREATED
        assert event["source"] == "flink"
        assert "event_id" in event
        assert "occurred_at" in event
        assert event["payload"] == payload

    def test_event_id_is_unique(self):
        payload = {}
        ids = {wrap_event("t", "k", payload)["event_id"] for _ in range(100)}
        assert len(ids) == 100


class TestCorrelationThreshold:
    def test_min_alerts_constant(self):
        assert MIN_ALERTS_FOR_INCIDENT == 2

    def test_correlated_group_fields(self):
        group = CorrelatedGroup(
            incident_id=str(uuid.uuid4()),
            service="checkout-api",
            severity="critical",
            symptom="5xx_rate_high",
            alert_ids=[str(uuid.uuid4()), str(uuid.uuid4())],
            alert_count=2,
            window_start=datetime.now(timezone.utc).isoformat(),
            window_end=datetime.now(timezone.utc).isoformat(),
            action="create",
        )
        assert group.service == "checkout-api"
        assert group.alert_count == 2
        assert group.action == "create"
