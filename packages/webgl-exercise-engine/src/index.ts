import { ExerciseScene, resolveScene, sampleScene } from "./exerciseScene";

type GL = WebGLRenderingContext | WebGL2RenderingContext;

export class ExerciseRenderer {
  private readonly gl: GL;
  private readonly scene: ExerciseScene;
  private readonly program: WebGLProgram;
  private readonly positionBuffer: WebGLBuffer;
  private readonly positionLocation: number;
  private readonly colorLocation: WebGLUniformLocation;
  private animationId = 0;
  private startedAt = performance.now();

  constructor(
    private readonly canvas: HTMLCanvasElement,
    exerciseId = "squat"
  ) {
    const gl = canvas.getContext("webgl2", { antialias: true })
      ?? canvas.getContext("webgl", { antialias: true });
    if (!gl) {
      throw new Error("WebGL is not supported in this browser");
    }

    this.gl = gl;
    this.scene = resolveScene(exerciseId);
    this.program = createProgram(gl);
    const buffer = gl.createBuffer();
    if (!buffer) {
      throw new Error("Unable to allocate WebGL buffer");
    }
    this.positionBuffer = buffer;
    this.positionLocation = gl.getAttribLocation(this.program, "a_position");
    const colorLocation = gl.getUniformLocation(this.program, "u_color");
    if (!colorLocation) {
      throw new Error("Unable to resolve WebGL color uniform");
    }
    this.colorLocation = colorLocation;
  }

  start(): void {
    this.stop();
    this.startedAt = performance.now();
    const tick = () => {
      this.render(performance.now());
      this.animationId = requestAnimationFrame(tick);
    };
    this.animationId = requestAnimationFrame(tick);
  }

  stop(): void {
    if (this.animationId !== 0) {
      cancelAnimationFrame(this.animationId);
      this.animationId = 0;
    }
  }

  private render(now: number): void {
    this.resize();
    const elapsed = (now - this.startedAt) / 1000;
    const phase = (elapsed % 2.4) / 2.4;
    const pose = sampleScene(this.scene, phase);
    const vertices: number[] = [];

    for (const [from, to] of this.scene.edges) {
      const a = pose[from];
      const b = pose[to];
      if (!a || !b) {
        continue;
      }
      vertices.push(a.x, a.y, b.x, b.y);
    }

    const gl = this.gl;
    gl.viewport(0, 0, this.canvas.width, this.canvas.height);
    gl.clearColor(0.04, 0.07, 0.09, 1);
    gl.clear(gl.COLOR_BUFFER_BIT);
    gl.useProgram(this.program);
    gl.bindBuffer(gl.ARRAY_BUFFER, this.positionBuffer);
    gl.bufferData(gl.ARRAY_BUFFER, new Float32Array(vertices), gl.DYNAMIC_DRAW);
    gl.enableVertexAttribArray(this.positionLocation);
    gl.vertexAttribPointer(this.positionLocation, 2, gl.FLOAT, false, 0, 0);
    gl.uniform4f(this.colorLocation, 0.1, 0.86, 0.56, 1);
    gl.lineWidth(4);
    gl.drawArrays(gl.LINES, 0, vertices.length / 2);
  }

  private resize(): void {
    const ratio = window.devicePixelRatio || 1;
    const width = Math.max(1, Math.floor(this.canvas.clientWidth * ratio));
    const height = Math.max(1, Math.floor(this.canvas.clientHeight * ratio));
    if (this.canvas.width !== width || this.canvas.height !== height) {
      this.canvas.width = width;
      this.canvas.height = height;
    }
  }
}

export function mount(canvas: HTMLCanvasElement, exerciseId = "squat"): ExerciseRenderer {
  const renderer = new ExerciseRenderer(canvas, exerciseId);
  renderer.start();
  return renderer;
}

function createProgram(gl: GL): WebGLProgram {
  const vertex = compileShader(
    gl,
    gl.VERTEX_SHADER,
    `
      attribute vec2 a_position;
      void main() {
        gl_Position = vec4(a_position, 0.0, 1.0);
      }
    `
  );
  const fragment = compileShader(
    gl,
    gl.FRAGMENT_SHADER,
    `
      precision mediump float;
      uniform vec4 u_color;
      void main() {
        gl_FragColor = u_color;
      }
    `
  );
  const program = gl.createProgram();
  if (!program) {
    throw new Error("Unable to create WebGL program");
  }
  gl.attachShader(program, vertex);
  gl.attachShader(program, fragment);
  gl.linkProgram(program);
  if (!gl.getProgramParameter(program, gl.LINK_STATUS)) {
    throw new Error(gl.getProgramInfoLog(program) ?? "Unable to link WebGL program");
  }
  return program;
}

function compileShader(gl: GL, type: number, source: string): WebGLShader {
  const shader = gl.createShader(type);
  if (!shader) {
    throw new Error("Unable to create WebGL shader");
  }
  gl.shaderSource(shader, source);
  gl.compileShader(shader);
  if (!gl.getShaderParameter(shader, gl.COMPILE_STATUS)) {
    throw new Error(gl.getShaderInfoLog(shader) ?? "Unable to compile WebGL shader");
  }
  return shader;
}

declare global {
  interface Window {
    FitAIExerciseEngine: {
      mount: typeof mount;
    };
  }
}

window.FitAIExerciseEngine = { mount };
