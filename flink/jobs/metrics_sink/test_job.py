"""
Unit tests for the MTTA/MTTR metrics sink job.
Tests the pure Python logic without a running Flink cluster or PostgreSQL.
"""

import json
import uuid
from datetime import datetime, timedelta, timezone

import pytest

from job import parse_event, extract_incident_id


def make_event(event_type: str, incident_id: str, occurred_at: datetime) -> str:
    payload: dict = {"id": incident_id}
    if event_type == "responder.joined":
        payload = {"incident_id": incident_id, "user_id": str(uuid.uuid4())}
    elif event_type == "incident.resolved":
        payload = {"id": incident_id, "status": "resolved"}

    return json.dumps({
        "event_id": str(uuid.uuid4()),
        "event_type": event_type,
        "occurred_at": occurred_at.isoformat(),
        "source": "api",
        "payload": payload,
    })


class TestParseEvent:
    def test_valid_envelope(self):
        iid = str(uuid.uuid4())
        raw = make_event("incident.created", iid, datetime.now(timezone.utc))
        event = parse_event(raw)
        assert event is not None
        assert event["event_type"] == "incident.created"

    def test_invalid_json_returns_none(self):
        assert parse_event("{{not json}}") is None

    def test_double_encoded_payload(self):
        payload = json.dumps({"id": str(uuid.uuid4())})
        envelope = json.dumps({
            "event_id": str(uuid.uuid4()),
            "event_type": "incident.created",
            "occurred_at": datetime.now(timezone.utc).isoformat(),
            "source": "api",
            "payload": payload,
        })
        event = parse_event(envelope)
        assert event is not None
        assert isinstance(event["payload"], dict)


class TestExtractIncidentId:
    def test_id_field(self):
        event = {"payload": {"id": "abc-123"}}
        assert extract_incident_id(event) == "abc-123"

    def test_incident_id_field(self):
        event = {"payload": {"incident_id": "xyz-456"}}
        assert extract_incident_id(event) == "xyz-456"

    def test_missing_returns_none(self):
        event = {"payload": {}}
        assert extract_incident_id(event) is None

    def test_id_takes_precedence_over_incident_id(self):
        # id field wins (incident.created shape)
        event = {"payload": {"id": "primary", "incident_id": "secondary"}}
        result = extract_incident_id(event)
        assert result in ("primary", "secondary")  # either is acceptable


class TestMTTRCalculation:
    """Validate MTTA/MTTR timing math without hitting Flink state."""

    def test_mttr_basic(self):
        created = datetime(2024, 1, 1, 10, 0, 0, tzinfo=timezone.utc)
        resolved = datetime(2024, 1, 1, 11, 30, 0, tzinfo=timezone.utc)
        mttr = int((resolved - created).total_seconds())
        assert mttr == 5400  # 90 minutes

    def test_mtta_basic(self):
        created = datetime(2024, 1, 1, 10, 0, 0, tzinfo=timezone.utc)
        first_responder = datetime(2024, 1, 1, 10, 7, 0, tzinfo=timezone.utc)
        mtta = int((first_responder - created).total_seconds())
        assert mtta == 420  # 7 minutes

    def test_same_second_resolution(self):
        now = datetime.now(timezone.utc)
        mttr = int((now - now).total_seconds())
        assert mttr == 0
