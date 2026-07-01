function clamp01(value: f32): f32 {
  if (value < 0.0) {
    return 0.0;
  }
  if (value > 1.0) {
    return 1.0;
  }
  return value;
}

export function lerp(start: f32, end: f32, t: f32): f32 {
  const amount = clamp01(t);
  return start + (end - start) * amount;
}

export function easeInOut(t: f32): f32 {
  const amount = clamp01(t);
  return amount * amount * (3.0 - 2.0 * amount);
}

export function interpolateJoint(start: f32, end: f32, t: f32): f32 {
  return lerp(start, end, easeInOut(t));
}

export function scoreRepCadence(repSeconds: f32, targetSeconds: f32): f32 {
  if (repSeconds <= 0.0 || targetSeconds <= 0.0) {
    return 0.0;
  }
  const ratio = repSeconds > targetSeconds
    ? targetSeconds / repSeconds
    : repSeconds / targetSeconds;
  return clamp01(ratio);
}
