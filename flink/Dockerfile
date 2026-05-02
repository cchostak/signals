# ── Build Flink jobs image ────────────────────────────────────────────────────
FROM flink:1.19-scala_2.12 AS flink-base

# Install Python 3 + pip inside the Flink image
USER root
RUN apt-get update -qq && \
    apt-get install -y --no-install-recommends python3 python3-pip python3-dev libpq-dev && \
    rm -rf /var/lib/apt/lists/*

# Install PyFlink and job dependencies
COPY requirements.txt /opt/flink/jobs/requirements.txt
RUN pip3 install --no-cache-dir -r /opt/flink/jobs/requirements.txt

# Copy job sources
COPY jobs/ /opt/flink/jobs/

WORKDIR /opt/flink/jobs

# The actual Flink JM/TM images are managed via docker-compose.
# This image is used only to submit jobs via:
#   docker run --rm signalroom-flink python3 alert_correlator/job.py
CMD ["python3", "alert_correlator/job.py"]
