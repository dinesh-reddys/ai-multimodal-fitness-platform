// ignore: avoid_web_libraries_in_flutter
import 'dart:html' as html;
import 'dart:js_util' as js_util;
import 'dart:ui_web' as ui_web;

import 'package:flutter/material.dart';

class WasmAnimationBridge {
  WasmAnimationBridge() {
    if (_registered) {
      return;
    }
    _registered = true;
    ui_web.platformViewRegistry.registerViewFactory(_viewType, (int viewId) {
      final canvas = html.CanvasElement()
        ..id = 'fitai-exercise-canvas-$viewId'
        ..style.width = '100%'
        ..style.height = '100%'
        ..style.display = 'block';
      html.window.setTimeout(() {
        final engine = js_util.getProperty(html.window, 'FitAIExerciseEngine');
        if (engine != null) {
          js_util.callMethod(engine, 'mount', [canvas, 'squat']);
        }
      }, 0);
      return canvas;
    });
  }

  static const _viewType = 'fitai-exercise-canvas';
  static bool _registered = false;

  Widget buildExerciseCanvas({String exerciseId = 'squat'}) {
    return const HtmlElementView(viewType: _viewType);
  }
}
