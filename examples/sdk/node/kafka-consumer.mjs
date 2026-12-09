import { isSpanContextValid, SpanKind, SpanStatusCode } from '@opentelemetry/api';
import { attributes, emit, kafka, nonce, propagator, ROOT_CONTEXT, sdk, spanContext, topic, trace, tracer } from './kafka-tracing.mjs';

const consumer = kafka.consumer({ groupId: 'geko-pilot-' + nonce, allowAutoTopicCreation: false, sessionTimeout: 10000 });
const done = Promise.withResolvers();
const modes = new Set();
const timer = setTimeout(() => done.reject(new Error('Kafka message deadline exceeded')), 60000);
consumer.on(consumer.events.CRASH, () => done.reject(new Error('Kafka consumer crashed')));
try {
  await consumer.connect();
  await consumer.subscribe({ topic, fromBeginning: true });
  await consumer.run({ eachMessage: async ({ message, partition }) => {
    const body = JSON.parse(message.value.toString());
    if (body.nonce !== nonce || !['parent', 'linked'].includes(body.mode) || modes.has(body.mode)) throw new Error('Unexpected pilot message');
    const carrier = Object.create(null);
    for (const key of ['traceparent', 'tracestate']) {
      const value = message.headers?.[key];
      if (typeof value === 'string' || Buffer.isBuffer(value)) carrier[key] = value.toString();
    }
    const upstream = propagator.extract(ROOT_CONTEXT, carrier, { keys: c => Object.keys(c), get: (c, k) => c[k] });
    const parent = trace.getSpanContext(upstream);
    if (!parent || !isSpanContextValid(parent)) throw new Error('Kafka message lost trace context');
    // Single-message parent propagation is an explicit case. The linked case
    // starts a separate root, preserving correlation without merging traces.
    const span = tracer.startSpan('process ' + topic, {
      kind: SpanKind.CONSUMER, attributes: attributes('process'), links: [{ context: parent }],
    }, body.mode === 'parent' ? upstream : ROOT_CONTEXT);
    try {
      if (body.mode === 'linked') {
        const error = new Error('Kafka pilot handler rejected the message');
        span.recordException(error);
        span.setStatus({ code: SpanStatusCode.ERROR, message: error.message });
      }
    } finally { span.end(); }
    emit({ role: 'consumer', mode: body.mode, topic, offset: message.offset, partition,
      ...spanContext(span), upstream_trace_id: parent.traceId, upstream_span_id: parent.spanId });
    modes.add(body.mode);
    if (modes.size === 2) done.resolve();
  } });
  emit({ event: 'ready' });
  await done.promise;
} finally {
  clearTimeout(timer);
  try { await consumer.disconnect(); } finally { await sdk.shutdown(); }
}
