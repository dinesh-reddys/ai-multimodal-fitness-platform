class AnalysisResult {
  AnalysisResult({
    required this.status,
    required this.cacheHit,
    required this.confidence,
    required this.summary,
    required this.items,
    required this.clarifyingQuestions,
    this.sessionId,
    this.nutrition,
    this.workoutPlan,
    this.safetyNotes = const [],
  });

  final String status;
  final String? sessionId;
  final bool cacheHit;
  final double confidence;
  final String summary;
  final List<AnalyzedItem> items;
  final NutritionEstimate? nutrition;
  final WorkoutPlan? workoutPlan;
  final List<ClarifyingQuestion> clarifyingQuestions;
  final List<String> safetyNotes;

  bool get needsClarification => status == 'needs_clarification';

  factory AnalysisResult.fromJson(Map<String, dynamic> json) {
    return AnalysisResult(
      status: json['status'] as String? ?? 'complete',
      sessionId: json['session_id'] as String?,
      cacheHit: json['cache_hit'] as bool? ?? false,
      confidence: (json['confidence'] as num? ?? 0).toDouble(),
      summary: json['summary'] as String? ?? '',
      items: ((json['items'] as List?) ?? const [])
          .whereType<Map<String, dynamic>>()
          .map(AnalyzedItem.fromJson)
          .toList(),
      nutrition: json['nutrition'] is Map<String, dynamic>
          ? NutritionEstimate.fromJson(json['nutrition'] as Map<String, dynamic>)
          : null,
      workoutPlan: json['workout_plan'] is Map<String, dynamic>
          ? WorkoutPlan.fromJson(json['workout_plan'] as Map<String, dynamic>)
          : null,
      clarifyingQuestions: ((json['clarifying_questions'] as List?) ?? const [])
          .whereType<Map<String, dynamic>>()
          .map(ClarifyingQuestion.fromJson)
          .toList(),
      safetyNotes: ((json['safety_notes'] as List?) ?? const [])
          .whereType<String>()
          .toList(),
    );
  }
}

class AnalyzedItem {
  AnalyzedItem({
    required this.name,
    required this.category,
    required this.confidence,
    required this.metadata,
  });

  final String name;
  final String category;
  final double confidence;
  final Map<String, dynamic> metadata;

  factory AnalyzedItem.fromJson(Map<String, dynamic> json) {
    return AnalyzedItem(
      name: json['name'] as String? ?? 'Unknown',
      category: json['category'] as String? ?? 'unknown',
      confidence: (json['confidence'] as num? ?? 0).toDouble(),
      metadata: (json['metadata'] as Map?)?.cast<String, dynamic>() ?? const <String, dynamic>{},
    );
  }
}

class NutritionEstimate {
  NutritionEstimate({
    required this.caloriesKCal,
    required this.proteinG,
    required this.carbsG,
    required this.fatG,
    this.portion,
  });

  final double caloriesKCal;
  final double proteinG;
  final double carbsG;
  final double fatG;
  final String? portion;

  factory NutritionEstimate.fromJson(Map<String, dynamic> json) {
    return NutritionEstimate(
      caloriesKCal: (json['calories_kcal'] as num? ?? 0).toDouble(),
      proteinG: (json['protein_g'] as num? ?? 0).toDouble(),
      carbsG: (json['carbs_g'] as num? ?? 0).toDouble(),
      fatG: (json['fat_g'] as num? ?? 0).toDouble(),
      portion: json['portion'] as String?,
    );
  }
}

class WorkoutPlan {
  WorkoutPlan({
    required this.title,
    required this.daysPerWeek,
    required this.blocks,
  });

  final String title;
  final int daysPerWeek;
  final List<WorkoutBlock> blocks;

  factory WorkoutPlan.fromJson(Map<String, dynamic> json) {
    return WorkoutPlan(
      title: json['title'] as String? ?? 'Workout Plan',
      daysPerWeek: json['days_per_week'] as int? ?? 3,
      blocks: ((json['blocks'] as List?) ?? const [])
          .whereType<Map<String, dynamic>>()
          .map(WorkoutBlock.fromJson)
          .toList(),
    );
  }
}

class WorkoutBlock {
  WorkoutBlock({
    required this.name,
    required this.focus,
    required this.exercises,
  });

  final String name;
  final String focus;
  final List<Exercise> exercises;

  factory WorkoutBlock.fromJson(Map<String, dynamic> json) {
    return WorkoutBlock(
      name: json['name'] as String? ?? 'Block',
      focus: json['focus'] as String? ?? 'training',
      exercises: ((json['exercises'] as List?) ?? const [])
          .whereType<Map<String, dynamic>>()
          .map(Exercise.fromJson)
          .toList(),
    );
  }
}

class Exercise {
  Exercise({
    required this.name,
    required this.sets,
    required this.reps,
    required this.restSeconds,
    required this.cues,
  });

  final String name;
  final int sets;
  final String reps;
  final int restSeconds;
  final List<String> cues;

  factory Exercise.fromJson(Map<String, dynamic> json) {
    return Exercise(
      name: json['name'] as String? ?? 'Exercise',
      sets: json['sets'] as int? ?? 3,
      reps: json['reps'] as String? ?? '8-12',
      restSeconds: json['rest_seconds'] as int? ?? 60,
      cues: ((json['cues'] as List?) ?? const []).whereType<String>().toList(),
    );
  }
}

class ClarifyingQuestion {
  ClarifyingQuestion({
    required this.id,
    required this.prompt,
    required this.type,
    required this.options,
  });

  final String id;
  final String prompt;
  final String type;
  final List<String> options;

  factory ClarifyingQuestion.fromJson(Map<String, dynamic> json) {
    return ClarifyingQuestion(
      id: json['id'] as String? ?? '',
      prompt: json['prompt'] as String? ?? '',
      type: json['type'] as String? ?? 'text',
      options: ((json['options'] as List?) ?? const []).whereType<String>().toList(),
    );
  }
}
