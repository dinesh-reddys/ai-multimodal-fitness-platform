# WebGL Exercise Engine

Small TypeScript renderer for interactive exercise animations on Flutter Web.

Build:

```bash
npm install
npm run build
```

The package exposes `window.FitAIExerciseEngine.mount(canvas, exerciseId)`.

Flutter Web can register an `HtmlElementView`, create a canvas, and call the engine once the view is mounted.
