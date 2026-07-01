(function () {
  function mount(canvas, exerciseId) {
    var gl = canvas.getContext("webgl2", { antialias: true }) ||
      canvas.getContext("webgl", { antialias: true });
    if (!gl) {
      return { stop: function () {} };
    }

    var scene = createScene(exerciseId || "squat");
    var program = createProgram(gl);
    var buffer = gl.createBuffer();
    var position = gl.getAttribLocation(program, "a_position");
    var color = gl.getUniformLocation(program, "u_color");
    var animationId = 0;
    var startedAt = performance.now();

    function render(now) {
      resize(canvas);
      var elapsed = (now - startedAt) / 1000;
      var phase = (elapsed % 2.4) / 2.4;
      var pose = sample(scene, phase);
      var vertices = [];

      scene.edges.forEach(function (edge) {
        var a = pose[edge[0]];
        var b = pose[edge[1]];
        if (a && b) {
          vertices.push(a.x, a.y, b.x, b.y);
        }
      });

      gl.viewport(0, 0, canvas.width, canvas.height);
      gl.clearColor(0.04, 0.07, 0.09, 1);
      gl.clear(gl.COLOR_BUFFER_BIT);
      gl.useProgram(program);
      gl.bindBuffer(gl.ARRAY_BUFFER, buffer);
      gl.bufferData(gl.ARRAY_BUFFER, new Float32Array(vertices), gl.DYNAMIC_DRAW);
      gl.enableVertexAttribArray(position);
      gl.vertexAttribPointer(position, 2, gl.FLOAT, false, 0, 0);
      gl.uniform4f(color, 0.1, 0.86, 0.56, 1);
      gl.lineWidth(4);
      gl.drawArrays(gl.LINES, 0, vertices.length / 2);
      animationId = requestAnimationFrame(render);
    }

    animationId = requestAnimationFrame(render);
    return {
      stop: function () {
        if (animationId) {
          cancelAnimationFrame(animationId);
          animationId = 0;
        }
      }
    };
  }

  function resize(canvas) {
    var ratio = window.devicePixelRatio || 1;
    var width = Math.max(1, Math.floor(canvas.clientWidth * ratio));
    var height = Math.max(1, Math.floor(canvas.clientHeight * ratio));
    if (canvas.width !== width || canvas.height !== height) {
      canvas.width = width;
      canvas.height = height;
    }
  }

  function createScene() {
    return {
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
  }

  function sample(scene, phase) {
    var wrapped = phase - Math.floor(phase);
    for (var index = 0; index < scene.frames.length - 1; index += 1) {
      var current = scene.frames[index];
      var next = scene.frames[index + 1];
      if (wrapped >= current.at && wrapped <= next.at) {
        var localT = smoothstep((wrapped - current.at) / (next.at - current.at));
        return interpolate(current.joints, next.joints, localT);
      }
    }
    return scene.frames[0].joints;
  }

  function interpolate(start, end, t) {
    var output = {};
    Object.keys(start).forEach(function (key) {
      var a = start[key];
      var b = end[key] || a;
      output[key] = {
        x: a.x + (b.x - a.x) * t,
        y: a.y + (b.y - a.y) * t
      };
    });
    return output;
  }

  function smoothstep(value) {
    return value * value * (3 - 2 * value);
  }

  function createProgram(gl) {
    var vertex = compileShader(gl, gl.VERTEX_SHADER, "attribute vec2 a_position; void main() { gl_Position = vec4(a_position, 0.0, 1.0); }");
    var fragment = compileShader(gl, gl.FRAGMENT_SHADER, "precision mediump float; uniform vec4 u_color; void main() { gl_FragColor = u_color; }");
    var program = gl.createProgram();
    gl.attachShader(program, vertex);
    gl.attachShader(program, fragment);
    gl.linkProgram(program);
    return program;
  }

  function compileShader(gl, type, source) {
    var shader = gl.createShader(type);
    gl.shaderSource(shader, source);
    gl.compileShader(shader);
    return shader;
  }

  window.FitAIExerciseEngine = { mount: mount };
})();
