# page-dewarp: estimates the curvature of a book page from its lines of text and flattens it.
# Not part of `make pictures`; procedure and limits are in flatten.sh.
#   docker build -t stammbuch-dewarp server/dewarp        (downloads ~1.2 GB, afterwards works offline)
#   docker run --rm --network none -v <build/bilder/glatt/in>:/w:ro -v <build/bilder/glatt/out>:/o stammbuch-dewarp
# Second attempt for pages that fail: -e X=60 -e Y=50 (margin that the line search leaves out).
FROM python:3.12-slim
RUN apt-get update && apt-get install -y --no-install-recommends libgl1 libglib2.0-0 && rm -rf /var/lib/apt/lists/*
RUN pip install --no-cache-dir page-dewarp==0.3.4
WORKDIR /w
# -nb 1: keep greyscale (not black and white); -z 1.2: compute larger, flatten.sh scales back
CMD ["sh", "-c", "for f in *.png; do page-dewarp -nb 1 -x ${X:-40} -y ${Y:-40} -z 1.2 -o /o \"$f\" >/dev/null 2>&1 || echo \"ERROR $f\"; done"]
