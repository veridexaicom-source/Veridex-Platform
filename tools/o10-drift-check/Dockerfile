# O10 drift check (P1, G14-B11). The base is the digest the monitoring stack
# already runs (alert-sink, events-exporter). PyYAML is installed hash-locked,
# no other package. Build context: the REPOSITORY ROOT, so the image carries
# the same scripts/check-o10-argocd-config.py that CI tests, at the same
# relative path the runner loads it from.
FROM python:3.12-slim@sha256:2fe5997d249a808b8eeea52c58a1dbffbba28754dc11699ef5c029f2d818ce79
COPY tools/o10-drift-check/requirements.txt /tmp/requirements.txt
RUN pip install --no-cache-dir --disable-pip-version-check --only-binary=:all: --require-hashes \
        -r /tmp/requirements.txt \
    && rm /tmp/requirements.txt
COPY scripts/check-o10-argocd-config.py /app/scripts/check-o10-argocd-config.py
COPY tools/o10-drift-check/drift_check.py /app/tools/o10-drift-check/drift_check.py
# The committed guard, which each run compares the live objects with field by
# field. A change to it rebuilds this image (the workflow's path filter).
COPY kubernetes/cluster/policies/o10-network-policy-deferral.yaml /app/kubernetes/cluster/policies/o10-network-policy-deferral.yaml
# nobody; the CronJob asserts the same numerically.
USER 65534:65534
ENTRYPOINT ["python3", "/app/tools/o10-drift-check/drift_check.py"]
