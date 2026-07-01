import 'package:flutter/material.dart';

class WasmAnimationBridge {
  Widget buildExerciseCanvas({String exerciseId = 'squat'}) {
    return const DecoratedBox(
      decoration: BoxDecoration(color: Color(0xFF0A1116)),
      child: Center(
        child: Icon(Icons.view_in_ar_outlined, color: Color(0xFF19DB8F), size: 48),
      ),
    );
  }
}
