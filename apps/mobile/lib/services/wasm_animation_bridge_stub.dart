import 'package:flutter/material.dart';

class WasmAnimationBridge {
  Widget buildExerciseCanvas({String exerciseId = 'squat'}) {
    return const DecoratedBox(
      decoration: BoxDecoration(color: Color(0xFFE8EEF2)),
      child: Center(
        child: Icon(Icons.view_in_ar_outlined, size: 48),
      ),
    );
  }
}
