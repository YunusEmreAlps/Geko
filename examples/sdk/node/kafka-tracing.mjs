// Explicit instrumentation around real KafkaJS I/O, not an auto-instrumentation plugin.
import { context, ROOT_CONTEXT, trace } from '@opentelemetry/api';
import { W3CTraceContextPropagator } from '@opentelemetry/core';
import { NodeSDK } from '@opentelemetry/sdk-node';
import { OTLPTraceExporter } from '@opentelemetry/exporter-trace-otlp-proto';
import kafkaModule from 'kafkajs';

const { Kafka, logLevel, Partitioners } = kafkaModule;
const endpoint = new URL(process.env.OTEL_EXPORTER_OTLP_ENDPOINT);
if (!['127.0.0.1', 'localhost', '[::1]'].includes(endpoint.hostname)) throw new Error('Pilot exporter must use loopback');
if (!process.env.KAFKA_BROKERS || !process.env.KAFKA_TOPIC || !process.env.KAFKA_PILOT_NONCE) throw new Error('Pilot broker, topic and nonce are required');
export const topic = process.env.KAFKA_TOPIC;
export const nonce = process.env.KAFKA_PILOT_NONCE;
export const privatePayload = 'kafka-pilot-private-payload-marker';
export const kafka = new Kafka({
  clientId: process.env.OTEL_SERVICE_NAME,
  brokers: process.env.KAFKA_BROKERS.split(','),
  logLevel: logLevel.NOTHING,
  connectionTimeout: 3000, requestTimeout: 5000,
  retry: { initialRetryTime: 100, retries: 2, maxRetryTime: 1000 },
});
export const producerOptions = { createPartitioner: Partitioners.DefaultPartitioner, allowAutoTopicCreation: false };
export const sdk = new NodeSDK({ traceExporter: new OTLPTraceExporter() });
sdk.start();
export const tracer = trace.getTracer('geko.kafka.pilot', '1.0.0');
export const propagator = new W3CTraceContextPropagator();
export const attributes = operation => ({
  'messaging.system.name': 'kafka', 'messaging.system': 'kafka',
  'messaging.operation.type': operation, 'messaging.destination.name': topic,
});
export const spanContext = span => ({ trace_id: span.spanContext().traceId, span_id: span.spanContext().spanId });
export const emit = value => console.log(JSON.stringify(value));
export { context, ROOT_CONTEXT, trace };
