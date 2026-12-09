"""Validate real KafkaJS/OTel propagation against an isolated local Geko.

Owns one loopback-only Kafka container and a temporary token-protected Geko.
Requires Docker, Node and installed examples/sdk/node dependencies. Does not
contact an existing broker or Geko, publish releases or modify global settings.
"""
import argparse
from contextlib import ExitStack
import hashlib
import json
import os
from pathlib import Path
import re
import secrets
import socket
import subprocess
import tempfile
import time
import urllib.request

ROOT = Path(__file__).resolve().parents[1]
IMAGE = 'apache/kafka:3.9.1'
PRIVATE_PAYLOAD = 'kafka-pilot-private-payload-marker'
EXCEPTION = 'Kafka pilot handler rejected the message'
KEYS = ['messaging.system.name', 'messaging.system', 'messaging.operation.type', 'messaging.destination.name']


def require(condition, message):
    if not condition:
        raise RuntimeError(message)


def valid_id(value, size):
    return isinstance(value, str) and re.fullmatch('[0-9a-f]{' + str(size) + '}', value) and int(value, 16) != 0


def map_section(document):
    found = re.search(r'<section\b[^>]*\bid="service-map"[^>]*>(.*?)</section>', document, re.S)
    require(found is not None, 'service map unavailable')
    return found[1]


def validate_phase(producers, consumers, pages, graphs, *, topic, run_id, strict):
    require(len(producers) == len(consumers) == 2, 'expected two sent and consumed messages')
    send = {row['mode']: row for row in producers}
    receive = {row['mode']: row for row in consumers}
    require(set(send) == set(receive) == {'parent', 'linked'}, 'missing messaging cases')
    producer_traces = {row['trace_id'] for row in producers}
    require(len(producer_traces) == 2 and receive['linked']['trace_id'] not in producer_traces, 'linked consumer must use a distinct trace')
    expected_ids = {row['trace_id'] for row in producers + consumers}
    require(set(pages) == set(graphs) == expected_ids, 'trace coverage mismatch')
    for trace_id, page in pages.items():
        require(page['trace'].get('trace_id') == trace_id, 'response trace identity mismatch')
    require(PRIVATE_PAYLOAD not in json.dumps(pages), 'payload was retained')
    for mode in ['parent', 'linked']:
        producer, consumer = send[mode], receive[mode]
        for row in [producer, consumer]:
            require(valid_id(row.get('trace_id'), 32) and valid_id(row.get('span_id'), 16), 'invalid context identity')
            require(row.get('topic') == topic, 'wrong topic')
        require(consumer.get('upstream_trace_id') == producer['trace_id'] and consumer.get('upstream_span_id') == producer['span_id'], 'propagated context mismatch')
        require(isinstance(consumer.get('offset'), str) and consumer['offset'].isdigit(), 'no broker offset')
        require(producer.get('offset') == consumer['offset'] and producer.get('partition') == consumer.get('partition') == 0, 'broker acknowledgement/consumer offset mismatch')
        sender_page, worker_page = pages[producer['trace_id']], pages[consumer['trace_id']]
        def find(page, row, service, kind, operation):
            spans = [span for span in page['spans'] if span['span_id'] == row['span_id']]
            require(len(spans) == 1, 'missing or duplicate stored span')
            span = spans[0]
            require(span['service'] == service and span['kind'] == kind, 'service/kind identity mismatch')
            resource = span['resource_attributes']
            require(resource.get('service.namespace') == 'KafkaPilot' and resource.get('geko.run.id') == run_id and resource.get('deployment.environment.name') == 'test', 'resource/run identity mismatch')
            require(resource.get('telemetry.sdk.language') == 'nodejs' and resource.get('telemetry.sdk.version'), 'SDK metadata missing')
            require(span['otel'].get('present'), 'OTel capture metadata unavailable')
            attrs = span['attributes']
            if strict:
                require(not any(key in attrs for key in KEYS), 'strict retained extra messaging attributes')
            else:
                require(attrs.get('messaging.system.name') == 'kafka' and attrs.get('messaging.operation.type') == operation and attrs.get('messaging.destination.name') == topic, 'messaging capture missing')
            return span
        find(sender_page, producer, 'kafka-producer', 4, 'send')
        worker = find(worker_page, consumer, 'kafka-consumer', 5, 'process')
        require(any(link.get('trace_id') == producer['trace_id'] and link.get('span_id') == producer['span_id'] for link in worker['otel'].get('links', [])), 'exact producer link missing')
        if mode == 'parent':
            require(consumer['trace_id'] == producer['trace_id'] and worker.get('parent_span_id') == producer['span_id'], 'stored parent propagation missing')
            require('also 1 explicit Span Links' in map_section(graphs[producer['trace_id']]), 'parent/link graph qualifier missing')
        else:
            require(consumer['trace_id'] != producer['trace_id'] and not worker.get('parent_span_id'), 'linked process must remain a distinct root without parent')
            exceptions = [event for event in worker['events'] if event['name'] == 'exception']
            require(exceptions and (worker_page['trace'].get('evidence') or {}).get('classification') == 'exception', 'consumer exception evidence missing')
            if strict:
                fingerprint = hashlib.sha256(EXCEPTION.encode('utf-8')).hexdigest()
                require(EXCEPTION not in json.dumps(worker_page) and exceptions[0]['attributes'].get('exception.message_hash') == fingerprint, 'strict exception boundary failed')
            else:
                require(exceptions[0]['attributes'].get('exception.message') == EXCEPTION, 'unexpected consumer exception')
            require('1 Span Link targets outside this snapshot' in map_section(graphs[consumer['trace_id']]), 'cross-trace coverage qualifier missing')
        for trace_id in {producer['trace_id'], consumer['trace_id']}:
            graph = map_section(graphs[trace_id])
            if strict:
                require(topic not in graph and 'kafka ·' not in graph, 'strict graph leaked old target labels')
            else:
                require(topic in graph and 'kafka ·' in graph, 'messaging observation missing from graph')
    return dict(parent_context_propagated=True, distinct_trace_link_preserved=True,
                failure_evidence=True, payload_not_retained=True, strict_capture_verified=True if strict else None)


def free_port():
    with socket.socket() as listener:
        listener.bind(('127.0.0.1', 0))
        return listener.getsockname()[1]


def records(text):
    return [json.loads(line) for line in text.splitlines() if line.startswith('{')]


def stop(process):
    if process is not None and process.poll() is None:
        process.terminate()
        try:
            process.wait(timeout=15)
        except subprocess.TimeoutExpired:
            process.kill()
            process.wait(timeout=10)


def validate_docker_endpoint(endpoint):
    require(endpoint.startswith('unix:///') or endpoint.lower().startswith('npipe:////./pipe/'), 'Kafka pilot requires a local Unix socket or Windows Docker pipe')


def local_docker_endpoint(env, command):
    if env.get('DOCKER_CONTEXT'):
        name = env['DOCKER_CONTEXT']
    elif env.get('DOCKER_HOST'):
        validate_docker_endpoint(env['DOCKER_HOST'])
        return
    else:
        name = command(['docker', 'context', 'show'])
    endpoint = command(['docker', 'context', 'inspect', '--format', '{{.Endpoints.docker.Host}}', '--', name])
    validate_docker_endpoint(endpoint)


def cleanup_container(name, owner, run=subprocess.run):
    result = run(['docker', 'inspect', '--type', 'container', '--format', '{{index .Config.Labels "dev.geko.run"}}', name], capture_output=True, text=True, timeout=30)
    if result.returncode:
        require('no such' in result.stderr.lower(), 'cannot verify Kafka container cleanup ownership')
        return
    require(result.stdout.strip() == owner, 'refusing to remove a container not owned by this pilot')
    removed = run(['docker', 'rm', '-f', name], capture_output=True, text=True, timeout=30)
    require(removed.returncode == 0 or 'no such' in removed.stderr.lower(), 'Kafka container removal failed')


def finalize_report(report, output, cleanup, redact):
    errors = []
    for operation in cleanup:
        try:
            operation()
        except Exception as error:
            errors.append(redact(error))
    report['cleanup_verified'] = not errors
    if errors:
        report['complete'] = False
        report['cleanup_errors'] = errors
    output.parent.mkdir(parents=True, exist_ok=True)
    temporary = output.with_name(output.name + '.' + secrets.token_hex(8) + '.tmp')
    try:
        temporary.write_text(json.dumps(report, indent=2) + '\n', encoding='utf-8')
        os.replace(temporary, output)
    finally:
        temporary.unlink(missing_ok=True)
    return not errors


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument('--binary', required=True, type=Path)
    parser.add_argument('--output', type=Path, default=ROOT / 'dist/kafka-pilot/report.json')
    args = parser.parse_args()
    binary = args.binary.resolve()
    token = secrets.token_hex(32)
    base_env = {k: v for k, v in os.environ.items() if not k.startswith(('GEKO_', 'OTEL_', 'KAFKA_'))}
    server = worker = None
    container = None
    owner = secrets.token_hex(16)
    container_name = 'geko-kafka-pilot-' + owner
    attempted_container = False
    broker_port, geko_port = free_port(), free_port()
    while geko_port == broker_port:
        geko_port = free_port()
    base = f'http://127.0.0.1:{geko_port}'
    report = dict(complete=False, broker_image=IMAGE, phases=[])
    def safe(value):
        return str(value).replace(token, '<redacted>').replace(PRIVATE_PAYLOAD, '<payload-redacted>')
    def command(argv, **kwargs):
        result = subprocess.run(argv, capture_output=True, text=True, timeout=180, **kwargs)
        require(result.returncode == 0, argv[0] + ' failed: ' + safe(result.stderr[-2000:]))
        return result.stdout.strip()
    try:
        finalize_report(report, args.output, [], safe)
        require(binary.is_file(), 'build the Geko binary first')
        require((ROOT / 'examples/sdk/node/node_modules/kafkajs/package.json').is_file(), 'install Node example dependencies first')
        report['binary_sha256'] = hashlib.sha256(binary.read_bytes()).hexdigest()
        local_docker_endpoint(os.environ, command)
        report['local_docker_endpoint_verified'] = True
        attempted_container = True
        container = command(['docker', 'run', '-d', '--rm', '--name', container_name, '--cpus', '2', '--memory', '1g',
            '--label', 'dev.geko.run=' + owner,
            '--label', 'dev.geko.purpose=kafka-pilot', '-p', f'127.0.0.1:{broker_port}:9092',
            '-e', 'KAFKA_NODE_ID=1', '-e', 'KAFKA_PROCESS_ROLES=broker,controller',
            '-e', 'KAFKA_LISTENERS=PLAINTEXT://:9092,CONTROLLER://:9093',
            '-e', f'KAFKA_ADVERTISED_LISTENERS=PLAINTEXT://127.0.0.1:{broker_port}',
            '-e', 'KAFKA_LISTENER_SECURITY_PROTOCOL_MAP=PLAINTEXT:PLAINTEXT,CONTROLLER:PLAINTEXT',
            '-e', 'KAFKA_CONTROLLER_LISTENER_NAMES=CONTROLLER', '-e', 'KAFKA_CONTROLLER_QUORUM_VOTERS=1@localhost:9093',
            '-e', 'KAFKA_OFFSETS_TOPIC_REPLICATION_FACTOR=1', '-e', 'KAFKA_TRANSACTION_STATE_LOG_REPLICATION_FACTOR=1',
            '-e', 'KAFKA_TRANSACTION_STATE_LOG_MIN_ISR=1', '-e', 'KAFKA_GROUP_INITIAL_REBALANCE_DELAY_MS=0',
            '-e', 'KAFKA_NUM_PARTITIONS=1', '-e', 'KAFKA_HEAP_OPTS=-Xms128m -Xmx512m', IMAGE])
        require(re.fullmatch('[0-9a-f]{64}', container), 'unexpected Docker container identity')
        report['broker_image_id'] = command(['docker', 'inspect', container, '--format', '{{.Image}}'])
        report['broker_digest'] = command(['docker', 'image', 'inspect', report['broker_image_id'], '--format', '{{index .RepoDigests 0}}'])
        package = json.loads((ROOT / 'examples/sdk/node/package-lock.json').read_text())
        report['client_versions'] = {key: package['packages']['node_modules/' + key]['version'] for key in ['kafkajs', '@opentelemetry/api', '@opentelemetry/core', '@opentelemetry/sdk-node', '@opentelemetry/exporter-trace-otlp-proto']}
        report['node_version'] = command(['node', '--version'])
        with tempfile.TemporaryDirectory(prefix='geko-kafka-pilot-') as directory, ExitStack() as processes:
            directory = Path(directory)
            config = 'redaction: best_effort\nattribute_retention:\n  span: [' + ', '.join(KEYS) + ']\n'
            (directory / 'geko.yaml').write_text(config, encoding='utf-8')
            with (directory / 'server.log').open('w', encoding='utf-8') as log:
                server = subprocess.Popen([str(binary), 'serve'], cwd=directory,
                    env=dict(base_env, GEKO_LISTEN_ADDR=f'127.0.0.1:{geko_port}', GEKO_DB_PATH=str(directory / 'geko.db'), GEKO_ACCESS_TOKEN=token),
                    stdout=log, stderr=log, creationflags=subprocess.CREATE_NO_WINDOW if os.name == 'nt' else 0)
                processes.callback(stop, server)
                opener = urllib.request.build_opener(urllib.request.ProxyHandler({}))
                def request(path, body=None, raw=False):
                    headers = {'Authorization': 'Bearer ' + token}
                    if body is not None:
                        body = json.dumps(body).encode()
                        headers['Content-Type'] = 'application/json'
                    req = urllib.request.Request(base + path, data=body, headers=headers)
                    with opener.open(req, timeout=10) as response:
                        data = response.read().decode()
                        return data if raw else json.loads(data)
                deadline = time.monotonic() + 30
                while True:
                    require(server.poll() is None, 'Geko exited before readiness')
                    try:
                        request('/readyz', raw=True)
                        break
                    except OSError:
                        require(time.monotonic() < deadline, 'Geko readiness timed out')
                        time.sleep(0.1)
                old_trace_ids, old_topic = [], None
                for strict in [False, True]:
                    if strict:
                        operations = request('/api/v1/settings/operations')
                        policy = dict(operations['policy'], redaction='strict')
                        request('/api/v1/settings/operations', dict(revision=operations['revision'], policy=policy, confirmed=True))
                        for trace_id in old_trace_ids:
                            require(old_topic not in map_section(request('/traces/' + trace_id, raw=True)), 'live strict leaked historical graph labels')
                        report['live_strict_hides_historical_labels'] = True
                    nonce, run_id = secrets.token_hex(8), secrets.token_hex(16)
                    topic = 'geko-pilot-' + nonce
                    env = dict(base_env, KAFKA_BROKERS=f'127.0.0.1:{broker_port}', KAFKA_TOPIC=topic, KAFKA_PILOT_NONCE=nonce,
                        OTEL_SERVICE_NAME='kafka-producer', OTEL_RESOURCE_ATTRIBUTES=f'service.namespace=KafkaPilot,deployment.environment.name=test,geko.run.id={run_id}',
                        OTEL_EXPORTER_OTLP_ENDPOINT=base, OTEL_EXPORTER_OTLP_PROTOCOL='http/protobuf',
                        OTEL_EXPORTER_OTLP_HEADERS='authorization=Bearer%20' + token,
                        OTEL_METRICS_EXPORTER='none', OTEL_LOGS_EXPORTER='none', OTEL_TRACES_SAMPLER='always_on')
                    producer = ['node', str(ROOT / 'examples/sdk/node/kafka-producer.mjs')]
                    deadline = time.monotonic() + 90
                    while True:
                        prepared = subprocess.run(producer + ['prepare'], env=env, capture_output=True, text=True, timeout=20)
                        if prepared.returncode == 0:
                            break
                        require(time.monotonic() < deadline, 'Kafka readiness failed: ' + safe(prepared.stderr[-2000:]))
                        time.sleep(0.5)
                    out_path, err_path = directory / 'consumer.out', directory / 'consumer.err'
                    with out_path.open('w', encoding='utf-8') as out, err_path.open('w', encoding='utf-8') as err:
                        worker = subprocess.Popen(['node', str(ROOT / 'examples/sdk/node/kafka-consumer.mjs')],
                            env=dict(env, OTEL_SERVICE_NAME='kafka-consumer'), stdout=out, stderr=err,
                            creationflags=subprocess.CREATE_NO_WINDOW if os.name == 'nt' else 0)
                        processes.callback(stop, worker)
                        deadline = time.monotonic() + 60
                        while not any(row.get('event') == 'ready' for row in records(out_path.read_text(encoding='utf-8'))):
                            require(worker.poll() is None, 'consumer exited before ready: ' + safe(err_path.read_text(encoding='utf-8')[-2000:]))
                            require(time.monotonic() < deadline, 'consumer readiness timed out')
                            time.sleep(0.1)
                        sent = subprocess.run(producer, env=env, capture_output=True, text=True, timeout=90)
                        require(sent.returncode == 0, 'producer failed: ' + safe(sent.stderr[-2000:]))
                        worker.wait(timeout=90)
                        require(worker.returncode == 0, 'consumer failed: ' + safe(err_path.read_text(encoding='utf-8')[-2000:]))
                    producers = [row for row in records(sent.stdout) if row.get('role') == 'producer']
                    consumers = [row for row in records(out_path.read_text(encoding='utf-8')) if row.get('role') == 'consumer']
                    require(all(valid_id(row.get('trace_id'), 32) for row in producers + consumers), 'invalid exported trace context')
                    ids = {row['trace_id'] for row in producers + consumers}
                    pages = {trace_id: request('/api/v1/traces/' + trace_id) for trace_id in ids}
                    graphs = {trace_id: request('/traces/' + trace_id, raw=True) for trace_id in ids}
                    checks = validate_phase(producers, consumers, pages, graphs, topic=topic, run_id=run_id, strict=strict)
                    sdk_versions = sorted({span['resource_attributes']['telemetry.sdk.version'] for page in pages.values() for span in page['spans']})
                    report['phases'].append(dict(redaction='strict' if strict else 'best_effort', checks=checks,
                        producer_trace_ids=[row['trace_id'] for row in producers], consumer_trace_ids=[row['trace_id'] for row in consumers], telemetry_sdk_versions=sdk_versions,
                        evidence=[dict(mode=row['mode'], **{key: row[key] for key in ['trace_id', 'span_id', 'partition', 'offset']}) for row in producers],
                        consumed=[{key: row[key] for key in ['mode', 'trace_id', 'span_id', 'upstream_trace_id', 'upstream_span_id', 'partition', 'offset']} for row in consumers]))
                    print(json.dumps(dict(redaction=report['phases'][-1]['redaction'], checks=checks)), flush=True)
                    old_trace_ids, old_topic = list(ids), topic
                stop(server)
                server = None
        report['complete'] = True
    except Exception as error:
        report['complete'] = False
        report['error'] = safe(error)
        raise
    finally:
        cleanup = [lambda: stop(worker), lambda: stop(server)]
        if attempted_container:
            cleanup.append(lambda: cleanup_container(container_name, owner))
        if not finalize_report(report, args.output, cleanup, safe) and 'error' not in report:
            raise RuntimeError('Kafka pilot cleanup failed; see report')


if __name__ == '__main__':
    main()
