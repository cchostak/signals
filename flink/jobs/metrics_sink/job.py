"""
SignalRoom — Flink MTTA/MTTR Metrics Sink Job

Consumes incident lifecycle events to calculate and persist:
  - MTTA (Mean Time To Assign): incident.created → first responder.joined
  - MTTR (Mean Time To Resolve): incident.created → incident.resolved

Results are written to PostgreSQL `incident_metrics` table, making them
available to the API's dashboard stats endpoint.
"""

import json
import logging
import os
import psycopg2
from datetime import datetime, timezone
from typing import Optional

from pyflink.common import WatermarkStrategy
from pyflink.common.serialization import SimpleStringSchema
from pyflink.datastream import StreamExecutionEnvironment, RuntimeExecutionMode
from pyflink.datastream.connectors.kafka import (
    KafkaSource,
    KafkaOffsetResetStrategy,
)
from pyflink.datastream.functions import MapFunction, KeyedProcessFunction
from pyflink.datastream.state import ValueStateDescriptor
from pyflink.common.typeinfo import Types

logging.basicConfig(level=logging.INFO)
log = logging.getLogger("metrics_sink")

KAFKA_BROKERS = os.getenv("KAFKA_BROKERS", "localhost:9092")
DATABASE_URL = os.getenv(
    "DATABASE_URL",
    "postgres://signalroom:signalroom@localhost:5432/signalroom",
)

TOPICS = [
    "incident.created",
    "responder.joined",
    "incident.resolved",
]


# ─── Event parsing ────────────────────────────────────────────────────────────

def parse_event(raw: str) -> Optional[dict]:
    """Unwrap the SignalRoom event envelope."""
    try:
        envelope = json.loads(raw)
        payload = envelope.get("payload", {})
        if isinstance(payload, str):
            payload = json.loads(payload)
        return {
            "event_type": envelope.get("event_type"),
            "occurred_at": envelope.get("occurred_at"),
            "payload": payload,
        }
    except Exception as e:
        log.warning(f"Failed to parse event: {e}")
        return None


def extract_incident_id(event: dict) -> Optional[str]:
    """Pull incident_id from whatever shape the payload takes."""
    p = event.get("payload", {})
    return (
        p.get("incident_id")
        or p.get("id")
        or None
    )


# ─── Stateful processor ───────────────────────────────────────────────────────

class MetricsAccumulator(KeyedProcessFunction):
    """
    Keyed by incident_id. Tracks:
      - created_at timestamp (from incident.created)
      - first_responder_at (from first responder.joined)
      - resolved_at (from incident.resolved)

    When resolved_at is set, writes the final metrics to PostgreSQL.
    """

    def open(self, runtime_context):
        self.created_at_state = runtime_context.get_state(
            ValueStateDescriptor("created_at", Types.STRING())
        )
        self.mtta_state = runtime_context.get_state(
            ValueStateDescriptor("mtta", Types.INT())
        )

    def process_element(self, event, ctx):
        if event is None:
            return

        incident_id = extract_incident_id(event)
        if not incident_id:
            return

        event_type = event.get("event_type")
        occurred_at_str = event.get("occurred_at", "")

        try:
            occurred_at = datetime.fromisoformat(occurred_at_str.replace("Z", "+00:00"))
        except ValueError:
            occurred_at = datetime.now(timezone.utc)

        if event_type == "incident.created":
            self.created_at_state.update(occurred_at.isoformat())
            log.info(f"Tracking incident created: {incident_id}")

        elif event_type == "responder.joined":
            # Only record the FIRST responder join (MTTA)
            if self.mtta_state.value() is None:
                created_str = self.created_at_state.value()
                if created_str:
                    created_at = datetime.fromisoformat(created_str)
                    mtta = int((occurred_at - created_at).total_seconds())
                    self.mtta_state.update(mtta)
                    log.info(f"MTTA for {incident_id}: {mtta}s")

        elif event_type == "incident.resolved":
            created_str = self.created_at_state.value()
            mtta = self.mtta_state.value()
            if created_str:
                created_at = datetime.fromisoformat(created_str)
                mttr = int((occurred_at - created_at).total_seconds())
                write_metrics(incident_id, mtta, mttr)
                log.info(f"MTTR for {incident_id}: {mttr}s")
                # Clear state
                self.created_at_state.clear()
                self.mtta_state.clear()


# ─── PostgreSQL write ─────────────────────────────────────────────────────────

def write_metrics(incident_id: str, mtta: Optional[int], mttr: int):
    """Upsert metrics into PostgreSQL incident_metrics table."""
    try:
        conn = psycopg2.connect(DATABASE_URL)
        cur = conn.cursor()
        cur.execute(
            """
            INSERT INTO incident_metrics (incident_id, mtta_seconds, mttr_seconds, alert_count, updated_at)
            VALUES (%s, %s, %s, 0, NOW())
            ON CONFLICT (incident_id)
            DO UPDATE SET
                mtta_seconds = EXCLUDED.mtta_seconds,
                mttr_seconds = EXCLUDED.mttr_seconds,
                updated_at   = NOW()
            """,
            (incident_id, mtta, mttr),
        )
        conn.commit()
        cur.close()
        conn.close()
        log.info(f"Wrote metrics for incident {incident_id}: mtta={mtta}s mttr={mttr}s")
    except Exception as e:
        log.error(f"Failed to write metrics: {e}")


# ─── Job entry point ──────────────────────────────────────────────────────────

def build_job():
    env = StreamExecutionEnvironment.get_execution_environment()
    env.set_runtime_mode(RuntimeExecutionMode.STREAMING)
    env.set_parallelism(1)  # single-threaded: metrics ordering matters

    source = (
        KafkaSource.builder()
        .set_bootstrap_servers(KAFKA_BROKERS)
        .set_topics(*TOPICS)
        .set_group_id("flink-metrics-sink")
        .set_starting_offsets(KafkaOffsetResetStrategy.EARLIEST)
        .set_value_only_deserializer(SimpleStringSchema())
        .build()
    )

    stream = env.from_source(
        source,
        WatermarkStrategy.for_monotonous_timestamps(),
        "lifecycle-events-source",
    )

    (
        stream
        .map(parse_event, output_type=Types.PICKLED_BYTE_ARRAY())
        .filter(lambda e: e is not None and extract_incident_id(e) is not None)
        .key_by(lambda e: extract_incident_id(e))
        .process(MetricsAccumulator())
    )

    env.execute("signalroom-metrics-sink")


if __name__ == "__main__":
    build_job()
