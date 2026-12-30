# The model that hears the family's voice messages, on this machine (knowledge/EVIDENCE.md, section 4c).
# Every package is pinned with the hash of its wheel (requirements.txt; `make transcribe-lock` writes it).
FROM python:3.12-slim@sha256:df5f432ededef71dda688441d1e57f631b2427541ac6cce5cf65da41745d3f76
COPY requirements.txt /tmp/requirements.txt
RUN pip install --no-cache-dir --no-deps --require-hashes --only-binary=:all: -r /tmp/requirements.txt \
 && useradd --uid 10001 --create-home --shell /usr/sbin/nologin whisper
COPY transcribe.py test_transcribe.py /opt/
USER 10001:10001
WORKDIR /tmp
ENTRYPOINT ["python", "-I", "/opt/transcribe.py"]
