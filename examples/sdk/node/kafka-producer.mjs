import { SpanKind } from '@opentelemetry/api';
import { attributes, emit, kafka, nonce, privatePayload, producerOptions, propagator, ROOT_CONTEXT, sdk, spanContext, topic, trace, tracer } from './kafka-tracing.mjs';

let producer;
try {
  if (process.argv[2] === 'prepare') {
    const admin = kafka.admin();
    try {
      await admin.connect();
      await admin.createTopics({ waitForLeaders: true, topics: [{ topic, numPartitions: 1, replicationFactor: 1 }] });
      emit({ event: 'topic_ready' });
    } finally { await admin.disconnect(); }
  } else {
    producer = kafka.producer(producerOptions);
    await producer.connect();
    for (const mode of ['parent', 'linked']) {
      const span = tracer.startSpan('send ' + topic, { kind: SpanKind.PRODUCER, attributes: attributes('send') }, ROOT_CONTEXT);
      try {
        const headers = Object.create(null);
        propagator.inject(trace.setSpan(ROOT_CONTEXT, span), headers, { set(carrier, key, value) { carrier[key] = value; } });
        const value = JSON.stringify({ mode, nonce, privatePayload });
        // Negative capture probe: this synthetic body must never reach stored attributes.
        span.setAttribute('messaging.message.body', value);
        const acknowledgements = await producer.send({ topic, acks: -1, messages: [{ key: mode, value, headers }] });
        const ack = acknowledgements.find(row => row.topicName === topic && row.partition === 0);
        if (!ack || ack.errorCode !== 0 || !/^\d+$/.test(ack.baseOffset)) throw new Error('Kafka acknowledgement missing');
        emit({ role: 'producer', mode, topic, offset: ack.baseOffset, partition: ack.partition, ...spanContext(span) });
      } finally { span.end(); }
    }
  }
} finally {
  try { await producer?.disconnect(); } finally { await sdk.shutdown(); }
}
