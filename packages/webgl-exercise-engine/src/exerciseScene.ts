export type Joint = {
  x: number;
  y: number;
};

export type PoseFrame = {
  at: number;
  joints: Record<string, Joint>;
};

export type ExerciseScene = {
  id: string;
  targetFps: number;
  frames: PoseFrame[];
  edges: Array<[string, string]>;
};

export const squatScene: ExerciseScene = {
  id: "squat",
  targetFps: 120,
  edges: [
    ["head", "chest"],
    ["chest", "hip"],
    ["hip", "leftKnee"],
    ["leftKnee", "leftFoot"],
    ["hip", "rightKnee"],
    ["rightKnee", "rightFoot"],
    ["chest", "leftHand"],
    ["chest", "rightHand"]
  ],
  frames: [
    {
      at: 0,
      joints: {
        head: { x: 0, y: 0.72 },
        chest: { x: 0, y: 0.46 },
        hip: { x: 0, y: 0.12 },
        leftKnee: { x: -0.16, y: -0.28 },
        rightKnee: { x: 0.16, y: -0.28 },
        leftFoot: { x: -0.32, y: -0.74 },
        rightFoot: { x: 0.32, y: -0.74 },
        leftHand: { x: -0.36, y: 0.22 },
        rightHand: { x: 0.36, y: 0.22 }
      }
    },
    {
      at: 0.5,
      joints: {
        head: { x: 0, y: 0.42 },
        chest: { x: 0, y: 0.2 },
        hip: { x: 0, y: -0.14 },
        leftKnee: { x: -0.28, y: -0.38 },
        rightKnee: { x: 0.28, y: -0.38 },
        leftFoot: { x: -0.34, y: -0.74 },
        rightFoot: { x: 0.34, y: -0.74 },
        leftHand: { x: -0.38, y: 0.08 },
        rightHand: { x: 0.38, y: 0.08 }
      }
    },
    {
      at: 1,
      joints: {
        head: { x: 0, y: 0.72 },
        chest: { x: 0, y: 0.46 },
        hip: { x: 0, y: 0.12 },
        leftKnee: { x: -0.16, y: -0.28 },
        rightKnee: { x: 0.16, y: -0.28 },
        leftFoot: { x: -0.32, y: -0.74 },
        rightFoot: { x: 0.32, y: -0.74 },
        leftHand: { x: -0.36, y: 0.22 },
        rightHand: { x: 0.36, y: 0.22 }
      }
    }
  ]
};

export function resolveScene(exerciseId: string): ExerciseScene {
  switch (exerciseId) {
    case "squat":
    default:
      return squatScene;
  }
}

export function sampleScene(scene: ExerciseScene, phase: number): Record<string, Joint> {
  const frames = scene.frames;
  const wrapped = phase - Math.floor(phase);
  for (let index = 0; index < frames.length - 1; index += 1) {
    const current = frames[index];
    const next = frames[index + 1];
    if (wrapped >= current.at && wrapped <= next.at) {
      const localT = (wrapped - current.at) / (next.at - current.at);
      return interpolatePose(current.joints, next.joints, smoothstep(localT));
    }
  }
  return frames[0].joints;
}

function interpolatePose(
  start: Record<string, Joint>,
  end: Record<string, Joint>,
  t: number
): Record<string, Joint> {
  const output: Record<string, Joint> = {};
  for (const key of Object.keys(start)) {
    const a = start[key];
    const b = end[key] ?? a;
    output[key] = {
      x: a.x + (b.x - a.x) * t,
      y: a.y + (b.y - a.y) * t
    };
  }
  return output;
}

function smoothstep(value: number): number {
  return value * value * (3 - 2 * value);
}
