"""Contract tests for real Kafka pilot evidence; no broker required."""
import importlib.util
import hashlib
import json
from pathlib import Path
import subprocess
import sys
import tempfile
import unittest
from unittest.mock import patch

spec = importlib.util.spec_from_file_location('kafka_pilot', Path(__file__).with_name('smoke-kafka.py'))
pilot = importlib.util.module_from_spec(spec)
spec.loader.exec_module(pilot)


def fixture(strict=False):
    producers, consumers, pages, graphs = [], [], {}, {}
    topic, run_id = 'geko-pilot-fixture', 'a' * 32
    for i, mode in enumerate(['parent', 'linked'], 1):
        producer_id, consumer_id = f'{i:032x}', f'{i + 10:032x}'
        producer_span, consumer_span = f'{i:016x}', f'{i + 10:016x}'
        worker_trace = producer_id if mode == 'parent' else consumer_id
        producers.append(dict(mode=mode, trace_id=producer_id, span_id=producer_span, topic=topic, offset=str(i), partition=0))
        consumers.append(dict(mode=mode, trace_id=worker_trace, span_id=consumer_span,
                              upstream_trace_id=producer_id, upstream_span_id=producer_span, topic=topic, offset=str(i), partition=0))
        def span(span_id, service, kind, op):
            return dict(span_id=span_id, service=service, kind=kind, parent_span_id='',
                        attributes={} if strict else {'messaging.system.name': 'kafka', 'messaging.operation.type': op, 'messaging.destination.name': topic},
                        resource_attributes={'service.namespace': 'KafkaPilot', 'deployment.environment.name': 'test',
                                             'geko.run.id': run_id, 'telemetry.sdk.language': 'nodejs', 'telemetry.sdk.version': 'fixture'},
                        otel={'present': True, 'links': []}, events=[])
        sender = span(producer_span, 'kafka-producer', 4, 'send')
        worker = span(consumer_span, 'kafka-consumer', 5, 'process')
        worker['otel']['links'] = [dict(trace_id=producer_id, span_id=producer_span)]
        if mode == 'parent':
            worker['parent_span_id'] = producer_span
            pages[producer_id] = {'spans': [sender, worker], 'trace': {'trace_id': producer_id, 'evidence': None}}
        else:
            worker['events'] = [dict(name='exception', attributes={'exception.type': 'Error', **(
                {'exception.message_hash': hashlib.sha256(pilot.EXCEPTION.encode()).hexdigest()} if strict else {'exception.message': pilot.EXCEPTION})})]
            pages[producer_id] = {'spans': [sender], 'trace': {'trace_id': producer_id, 'evidence': None}}
            pages[worker_trace] = {'spans': [worker], 'trace': {'trace_id': worker_trace, 'evidence': {'classification': 'exception'}}}
        graphs[producer_id] = '<section id="service-map">' + ('' if strict else 'kafka · send ' + topic) + (
            ' also 1 explicit Span Links' if mode == 'parent' else '') + '</section>'
        graphs[worker_trace] = graphs.get(worker_trace, '<section id="service-map">' + (
            '' if strict else 'kafka · process ' + topic) + ' 1 Span Link targets outside this snapshot</section>')
    return producers, consumers, pages, graphs, dict(topic=topic, run_id=run_id, strict=strict)


class KafkaEvidenceTests(unittest.TestCase):
    def validate(self, data):
        return pilot.validate_phase(*data[:4], **data[4])

    def test_accepts_real_parent_and_distinct_link_contract(self):
        report = self.validate(fixture())
        self.assertTrue(report['parent_context_propagated'])
        self.assertTrue(report['distinct_trace_link_preserved'])
        self.assertTrue(report['failure_evidence'])
        self.assertIsNone(report['strict_capture_verified'])

    def test_strict_still_preserves_context_without_extra_capture(self):
        report = self.validate(fixture(True))
        self.assertTrue(report['strict_capture_verified'])

    def test_missing_upstream_context_fails(self):
        data = fixture(); data[1][0]['upstream_trace_id'] = '0' * 32
        with self.assertRaisesRegex(RuntimeError, 'context'):
            self.validate(data)

    def test_distinct_root_must_not_be_forged_as_parent(self):
        data = fixture(); data[2][data[1][1]['trace_id']]['spans'][0]['parent_span_id'] = data[0][1]['span_id']
        with self.assertRaisesRegex(RuntimeError, 'parent'):
            self.validate(data)

    def test_parent_propagation_must_be_stored(self):
        data = fixture(); data[2][data[0][0]['trace_id']]['spans'][1]['parent_span_id'] = ''
        with self.assertRaisesRegex(RuntimeError, 'parent'):
            self.validate(data)

    def test_cross_trace_span_id_collision_is_not_a_valid_link(self):
        data = fixture(); data[2][data[1][1]['trace_id']]['spans'][0]['otel']['links'][0]['trace_id'] = 'c' * 32
        with self.assertRaisesRegex(RuntimeError, 'link'):
            self.validate(data)

    def test_payload_and_missing_exception_are_not_success(self):
        for problem in ['payload', 'exception']:
            data = fixture(); worker = data[2][data[1][1]['trace_id']]['spans'][0]
            if problem == 'payload': worker['attributes']['custom.body'] = pilot.PRIVATE_PAYLOAD
            else: worker['events'] = []
            with self.assertRaises(RuntimeError): self.validate(data)

    def test_strict_rejects_retained_destination(self):
        data = fixture(True); data[2][data[0][0]['trace_id']]['spans'][0]['attributes']['messaging.destination.name'] = data[4]['topic']
        with self.assertRaisesRegex(RuntimeError, 'strict'):
            self.validate(data)

    def test_wrong_identity_and_missing_map_correlation_fail(self):
        for problem in ['identity', 'graph']:
            data = fixture()
            if problem == 'identity': data[2][data[0][0]['trace_id']]['spans'][0]['resource_attributes']['geko.run.id'] = 'bad'
            else: data[3][data[1][1]['trace_id']] = '<section id="service-map"></section>'
            with self.assertRaises(RuntimeError): self.validate(data)

    def test_exact_exception_and_response_identity_required(self):
        for problem in ['hash', 'message', 'trace', 'offset']:
            data = fixture(problem == 'hash')
            worker = data[2][data[1][1]['trace_id']]['spans'][0]
            if problem == 'hash': worker['events'][0]['attributes']['exception.message_hash'] = 'wrong'
            elif problem == 'message': worker['events'][0]['attributes']['exception.message'] = 'unrelated failure'
            elif problem == 'trace': data[2][data[0][0]['trace_id']]['trace']['trace_id'] = 'f' * 32
            else: data[1][1]['offset'] = data[1][0]['offset']
            with self.subTest(problem=problem), self.assertRaises(RuntimeError): self.validate(data)

    def test_only_local_docker_endpoints_are_allowed(self):
        for endpoint in ['unix:///var/run/docker.sock', 'npipe:////./pipe/dockerDesktopLinuxEngine']:
            pilot.validate_docker_endpoint(endpoint)
        for endpoint in ['ssh://host', 'tcp://127.0.0.1:2375', 'npipe:////remote/pipe/docker', '']:
            with self.subTest(endpoint=endpoint), self.assertRaises(RuntimeError): pilot.validate_docker_endpoint(endpoint)

    def test_container_cleanup_checks_ownership_and_errors(self):
        calls = []
        def fake(argv, **kwargs):
            calls.append(argv)
            return subprocess.CompletedProcess(argv, 0, stdout='owner' if 'inspect' in argv else '', stderr='')
        pilot.cleanup_container('geko-test', 'owner', run=fake)
        self.assertEqual(len(calls), 2)
        calls.clear()
        with self.assertRaises(RuntimeError): pilot.cleanup_container('geko-test', 'wrong-owner', run=fake)
        self.assertEqual(len(calls), 1)
        def failed(argv, **kwargs):
            return subprocess.CompletedProcess(argv, 0 if 'inspect' in argv else 1, stdout='owner', stderr='removal refused')
        with self.assertRaises(RuntimeError): pilot.cleanup_container('geko-test', 'owner', run=failed)

    def test_cleanup_failure_still_writes_failed_report(self):
        with tempfile.TemporaryDirectory() as directory:
            output = Path(directory) / 'report.json'
            report = {'complete': True, 'error': 'original error'}
            def cleanup(): raise subprocess.TimeoutExpired('docker', 30)
            self.assertFalse(pilot.finalize_report(report, output, [cleanup], str))
            data = json.loads(output.read_text())
            self.assertFalse(data['complete'])
            self.assertEqual(data['error'], 'original error')
            self.assertTrue(data['cleanup_errors'])

    def test_preflight_replaces_previous_success_without_docker_calls(self):
        with tempfile.TemporaryDirectory() as directory:
            output = Path(directory) / 'report.json'
            output.write_text('{"complete":true}')
            args = ['smoke-kafka.py', '--binary', str(Path(directory) / 'absent'), '--output', str(output)]
            with patch.object(sys, 'argv', args), patch.object(pilot.subprocess, 'run') as run:
                with self.assertRaises(RuntimeError): pilot.main()
                run.assert_not_called()
            self.assertFalse(json.loads(output.read_text())['complete'])


if __name__ == '__main__':
    unittest.main()
