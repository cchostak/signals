"""
SignalRoom — Flink Alert Correlator Job

Consumes from `alert.received`, groups identical (service, symptom) alerts
within a 5-minute tumbling window, and emits:
  - `incident.created`  when a new correlated incident is needed
  - `alert.correlated`  when alerts are grouped to an existing incident

Requires: PyFlink 1.19, confluent-kafka-python
"""

import json
import logging
import os
import uuid
from dataclasses import dataclass, asdict
from datetime import datetime, timezone
from typing import Optional

from pyflink.common import Time, WatermarkStrategy
from pyflink.common.serialization import SimpleStringSchema
from pyflink.datastream import StreamExecutionEnvironment, RuntimeExecutionMode
from pyflink.datastream.connectors.kafka import (
    KafkaSource,
    KafkaSink,
    KafkaRecordSerializationSchema,
    KafkaOffsetResetStrategy,
    DeliveryGuarantee,
)
from pyflink.datastream.functions import (
    ProcessWindowFunction,
    KeyedProcessFunction,
    RuntimeContext,
)
from pyflink.datastream.window import TumblingEventTimeWindows, SlidingEventTimeWindows
from pyflink.common.typeinfo import Types

logging.basicConfig(level=logging.INFO)
log = logging.getLogger("alert_correlator")

KAFKA_BROKERS = os.getenv("KAFKA_BROKERS", "localhost:9092")
TOPIC_ALERT_IN = "alert.received"
TOPIC_INCIDENT_CREATED = "incident.created"
TOPIC_ALERT_CORRELATED = "alert.correlated"

# Correlation window: if ≥2 same (service, symptom) alerts fire within this window → one incident
CORRELATION_WINDOW_MINUTES = 5
# Minimum alert count to trigger incident creation
MIN_ALERTS_FOR_INCIDENT = 2


@dataclass
class Alert:
    id: str
    source: str
    service: str
    severity: str
    symptom: str
    summary: str
    received_at: str


@dataclass
class CorrelatedGroup:
    """Emitted when alerts are grouped; used to create or update an incident."""
    incident_id: str
    service: str
    severity: str
    symptom: str
    alert_ids: list
    alert_count: int
    window_start: str
    window_end: str
    action: str  # "create" | "update"


def parse_alert_event(raw: str) -> Optional[Alert]:
    """Parse a Kafka event envelope and extract the Alert payload."""
    try:
        envelope = json.loads(raw)
        payload = envelope.get("payload", {})
        if isinstance(payload, str):
            payload = json.loads(payload)
        return Alert(
            id=payload.get("id", str(uuid.uuid4())),
            source=payload.get("source", "unknown"),
            service=payload.get("service", "unknown"),
            severity=payload.get("severity", "medium"),
            symptom=payload.get("symptom", "unknown"),
            summary=payload.get("summary", ""),
            received_at=payload.get("received_at", datetime.now(timezone.utc).isoformat()),
        )
    except Exception as e:
        log.warning(f"Failed to parse alert event: {e}")
        return None


class AlertCorrelatorWindowFunction(ProcessWindowFunction):
    """
    Groups alerts within a 5-minute tumbling window keyed by (service, symptom).
    If the group is large enough, emits a CorrelatedGroup.
    """

    def process(self, key, context, elements):
        alerts = [a for a in elements if a is not None]
        if len(alerts) < MIN_ALERTS_FOR_INCIDENT:
            return

        service, symptom = key.split("::", 1)
        # Use highest severity from the group
        severity = max(
            (a.severity for a in alerts),
            key=lambda s: {"critical": 4, "high": 3, "medium": 2, "low": 1}.get(s, 0),
        )

        window = context.window()
        group = CorrelatedGroup(
            incident_id=str(uuid.uuid4()),
            service=service,
            severity=severity,
            symptom=symptom,
            alert_ids=[a.id for a in alerts],
            alert_count=len(alerts),
            window_start=datetime.fromtimestamp(window.start / 1000, tz=timezone.utc).isoformat(),
            window_end=datetime.fromtimestamp(window.end / 1000, tz=timezone.utc).isoformat(),
            action="create",
        )
        yield json.dumps(wrap_event(TOPIC_INCIDENT_CREATED, service, asdict(group)))


def wrap_event(event_type: str, key: str, payload: dict) -> dict:
    """Wrap a payload in the standard SignalRoom event envelope."""
    return {
        "event_id": str(uuid.uuid4()),
        "event_type": event_type,
        "occurred_at": datetime.now(timezone.utc).isoformat(),
        "source": "flink",
        "payload": payload,
    }


def build_job():
    env = StreamExecutionEnvironment.get_execution_environment()
    env.set_runtime_mode(RuntimeExecutionMode.STREAMING)
    env.set_parallelism(2)

    # ── Kafka Source ─────────────────────────────────────────────────────────
    source = (
        KafkaSource.builder()
        .set_bootstrap_servers(KAFKA_BROKERS)
        .set_topics(TOPIC_ALERT_IN)
        .set_group_id("flink-alert-correlator")
        .set_starting_offsets(KafkaOffsetResetStrategy.LATEST)
        .set_value_only_deserializer(SimpleStringSchema())
        .build()
    )

    # ── Kafka Sink (incident.created) ─────────────────────────────────────────
    incident_sink = (
        KafkaSink.builder()
        .set_bootstrap_servers(KAFKA_BROKERS)
        .set_record_serializer(
            KafkaRecordSerializationSchema.builder()
            .set_topic(TOPIC_INCIDENT_CREATED)
            .set_value_serialization_schema(SimpleStringSchema())
            .build()
        )
        .set_delivery_guarantee(DeliveryGuarantee.AT_LEAST_ONCE)
        .build()
    )

    # ── Pipeline ──────────────────────────────────────────────────────────────
    stream = env.from_source(
        source,
        WatermarkStrategy.for_monotonous_timestamps(),
        "alert-received-source",
    )

    (
        stream
        # Parse raw JSON into Alert objects
        .map(parse_alert_event, output_type=Types.PICKLED_BYTE_ARRAY())
        .filter(lambda a: a is not None)
        # Key by service::symptom
        .key_by(lambda a: f"{a.service}::{a.symptom}")
        # 5-minute tumbling window
        .window(TumblingEventTimeWindows.of(Time.minutes(CORRELATION_WINDOW_MINUTES)))
        .process(AlertCorrelatorWindowFunction())
        # Sink correlated groups → incident.created topic
        .sink_to(incident_sink)
    )

    env.execute("signalroom-alert-correlator")


if __name__ == "__main__":
    build_job()
