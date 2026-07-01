import 'dart:convert';
import 'dart:typed_data';

import 'package:flutter/material.dart';
import 'package:image_picker/image_picker.dart';

import '../../models/analysis_result.dart';
import '../../services/api_client.dart';
import '../../services/wasm_animation_bridge.dart';
import '../workouts/workout_plan_page.dart';

enum AnalysisMode { food, equipment }

class AnalyzePage extends StatefulWidget {
  const AnalyzePage({required this.apiClient, super.key});

  final ApiClient apiClient;

  @override
  State<AnalyzePage> createState() => _AnalyzePageState();
}

class _AnalyzePageState extends State<AnalyzePage> {
  final _picker = ImagePicker();
  final _goalController = TextEditingController(text: 'strength');
  final _answerControllers = <String, TextEditingController>{};
  final _wasmBridge = WasmAnimationBridge();

  AnalysisMode _mode = AnalysisMode.equipment;
  Uint8List? _imageBytes;
  AnalysisResult? _result;
  bool _loading = false;
  String? _error;

  @override
  void dispose() {
    _goalController.dispose();
    for (final controller in _answerControllers.values) {
      controller.dispose();
    }
    super.dispose();
  }

  Future<void> _pickImage() async {
    final file = await _picker.pickImage(source: ImageSource.gallery, imageQuality: 88);
    if (file == null) {
      return;
    }
    final bytes = await file.readAsBytes();
    setState(() {
      _imageBytes = bytes;
      _result = null;
      _error = null;
    });
  }

  Future<void> _analyze() async {
    final imageBytes = _imageBytes;
    if (imageBytes == null) {
      setState(() => _error = 'Choose an image first.');
      return;
    }

    setState(() {
      _loading = true;
      _error = null;
    });

    try {
      final imageBase64 = base64Encode(imageBytes);
      final profile = {
        'goal': _goalController.text.trim(),
        'experience_level': 'intermediate',
        'training_days_per_week': 4,
      };
      final result = _mode == AnalysisMode.food
          ? await widget.apiClient.analyzeFood(
              imageBase64: imageBase64,
              userProfile: profile,
            )
          : await widget.apiClient.analyzeEquipment(
              imageBase64: imageBase64,
              userProfile: profile,
            );
      _prepareAnswerControllers(result);
      setState(() => _result = result);
    } catch (error) {
      setState(() => _error = error.toString());
    } finally {
      if (mounted) {
        setState(() => _loading = false);
      }
    }
  }

  Future<void> _submitClarification() async {
    final result = _result;
    final sessionId = result?.sessionId;
    if (sessionId == null) {
      return;
    }

    setState(() {
      _loading = true;
      _error = null;
    });

    try {
      final answers = {
        for (final entry in _answerControllers.entries) entry.key: entry.value.text.trim(),
      };
      final updated = await widget.apiClient.continueClarification(
        sessionId: sessionId,
        answers: answers,
      );
      _prepareAnswerControllers(updated);
      setState(() => _result = updated);
    } catch (error) {
      setState(() => _error = error.toString());
    } finally {
      if (mounted) {
        setState(() => _loading = false);
      }
    }
  }

  void _prepareAnswerControllers(AnalysisResult result) {
    for (final question in result.clarifyingQuestions) {
      _answerControllers.putIfAbsent(
        question.id,
        () => TextEditingController(),
      );
    }
  }

  @override
  Widget build(BuildContext context) {
    final result = _result;
    return Scaffold(
      appBar: AppBar(
        title: const Text('FitAI'),
        actions: [
          IconButton(
            tooltip: 'Pick image',
            onPressed: _pickImage,
            icon: const Icon(Icons.add_photo_alternate_outlined),
          ),
        ],
      ),
      body: SafeArea(
        child: LayoutBuilder(
          builder: (context, constraints) {
            final wide = constraints.maxWidth >= 900;
            final content = [
              _InputPanel(
                mode: _mode,
                imageBytes: _imageBytes,
                goalController: _goalController,
                loading: _loading,
                onModeChanged: (mode) => setState(() => _mode = mode),
                onPickImage: _pickImage,
                onAnalyze: _analyze,
                animation: _wasmBridge.buildExerciseCanvas(),
              ),
              _ResultPanel(
                result: result,
                error: _error,
                answerControllers: _answerControllers,
                onSubmitClarification: _submitClarification,
              ),
            ];
            return Padding(
              padding: const EdgeInsets.all(16),
              child: wide
                  ? Row(
                      crossAxisAlignment: CrossAxisAlignment.start,
                      children: [
                        Expanded(child: content[0]),
                        const SizedBox(width: 16),
                        Expanded(child: content[1]),
                      ],
                    )
                  : ListView(
                      children: [
                        content[0],
                        const SizedBox(height: 16),
                        content[1],
                      ],
                    ),
            );
          },
        ),
      ),
    );
  }
}

class _InputPanel extends StatelessWidget {
  const _InputPanel({
    required this.mode,
    required this.imageBytes,
    required this.goalController,
    required this.loading,
    required this.onModeChanged,
    required this.onPickImage,
    required this.onAnalyze,
    required this.animation,
  });

  final AnalysisMode mode;
  final Uint8List? imageBytes;
  final TextEditingController goalController;
  final bool loading;
  final ValueChanged<AnalysisMode> onModeChanged;
  final VoidCallback onPickImage;
  final VoidCallback onAnalyze;
  final Widget animation;

  @override
  Widget build(BuildContext context) {
    return Card(
      elevation: 0,
      shape: RoundedRectangleBorder(borderRadius: BorderRadius.circular(8)),
      child: Padding(
        padding: const EdgeInsets.all(16),
        child: Column(
          crossAxisAlignment: CrossAxisAlignment.stretch,
          children: [
            SegmentedButton<AnalysisMode>(
              segments: const [
                ButtonSegment(
                  value: AnalysisMode.equipment,
                  icon: Icon(Icons.fitness_center),
                  label: Text('Equipment'),
                ),
                ButtonSegment(
                  value: AnalysisMode.food,
                  icon: Icon(Icons.restaurant),
                  label: Text('Food'),
                ),
              ],
              selected: {mode},
              onSelectionChanged: (value) => onModeChanged(value.first),
            ),
            const SizedBox(height: 16),
            AspectRatio(
              aspectRatio: 16 / 9,
              child: ClipRRect(
                borderRadius: BorderRadius.circular(8),
                child: imageBytes == null
                    ? animation
                    : Image.memory(imageBytes!, fit: BoxFit.cover),
              ),
            ),
            const SizedBox(height: 16),
            TextField(
              controller: goalController,
              decoration: const InputDecoration(
                labelText: 'Goal',
                prefixIcon: Icon(Icons.flag_outlined),
                border: OutlineInputBorder(),
              ),
            ),
            const SizedBox(height: 12),
            Row(
              children: [
                Expanded(
                  child: OutlinedButton.icon(
                    onPressed: onPickImage,
                    icon: const Icon(Icons.image_search_outlined),
                    label: const Text('Image'),
                  ),
                ),
                const SizedBox(width: 12),
                Expanded(
                  child: FilledButton.icon(
                    onPressed: loading ? null : onAnalyze,
                    icon: loading
                        ? const SizedBox.square(
                            dimension: 18,
                            child: CircularProgressIndicator(strokeWidth: 2),
                          )
                        : const Icon(Icons.auto_awesome),
                    label: const Text('Analyze'),
                  ),
                ),
              ],
            ),
          ],
        ),
      ),
    );
  }
}

class _ResultPanel extends StatelessWidget {
  const _ResultPanel({
    required this.result,
    required this.error,
    required this.answerControllers,
    required this.onSubmitClarification,
  });

  final AnalysisResult? result;
  final String? error;
  final Map<String, TextEditingController> answerControllers;
  final VoidCallback onSubmitClarification;

  @override
  Widget build(BuildContext context) {
    if (error != null) {
      return _PanelShell(
        child: Text(error!, style: TextStyle(color: Theme.of(context).colorScheme.error)),
      );
    }
    if (result == null) {
      return const _PanelShell(
        child: Center(
          child: Icon(Icons.insights_outlined, size: 48),
        ),
      );
    }

    return _PanelShell(
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.start,
        children: [
          Row(
            children: [
              Expanded(
                child: Text(
                  result!.summary,
                  style: Theme.of(context).textTheme.titleMedium,
                ),
              ),
              if (result!.cacheHit)
                const Tooltip(
                  message: 'Served from cache',
                  child: Icon(Icons.offline_bolt_outlined),
                ),
            ],
          ),
          const SizedBox(height: 12),
          LinearProgressIndicator(value: result!.confidence.clamp(0, 1).toDouble()),
          const SizedBox(height: 16),
          if (result!.needsClarification) ...[
            for (final question in result!.clarifyingQuestions)
              Padding(
                padding: const EdgeInsets.only(bottom: 12),
                child: TextField(
                  controller: answerControllers[question.id],
                  decoration: InputDecoration(
                    labelText: question.prompt,
                    border: const OutlineInputBorder(),
                  ),
                ),
              ),
            FilledButton.icon(
              onPressed: onSubmitClarification,
              icon: const Icon(Icons.question_answer_outlined),
              label: const Text('Continue'),
            ),
          ] else ...[
            if (result!.nutrition != null) _NutritionGrid(nutrition: result!.nutrition!),
            if (result!.workoutPlan != null) WorkoutPlanView(plan: result!.workoutPlan!),
            for (final item in result!.items)
              ListTile(
                contentPadding: EdgeInsets.zero,
                leading: const Icon(Icons.check_circle_outline),
                title: Text(item.name),
                subtitle: Text('${item.category} ${(item.confidence * 100).round()}%'),
              ),
          ],
        ],
      ),
    );
  }
}

class _PanelShell extends StatelessWidget {
  const _PanelShell({required this.child});

  final Widget child;

  @override
  Widget build(BuildContext context) {
    return Card(
      elevation: 0,
      shape: RoundedRectangleBorder(borderRadius: BorderRadius.circular(8)),
      child: Padding(
        padding: const EdgeInsets.all(16),
        child: child,
      ),
    );
  }
}

class _NutritionGrid extends StatelessWidget {
  const _NutritionGrid({required this.nutrition});

  final NutritionEstimate nutrition;

  @override
  Widget build(BuildContext context) {
    final values = {
      'Calories': nutrition.caloriesKCal.toStringAsFixed(0),
      'Protein': '${nutrition.proteinG.toStringAsFixed(0)}g',
      'Carbs': '${nutrition.carbsG.toStringAsFixed(0)}g',
      'Fat': '${nutrition.fatG.toStringAsFixed(0)}g',
    };
    return GridView.count(
      crossAxisCount: 2,
      mainAxisSpacing: 8,
      crossAxisSpacing: 8,
      shrinkWrap: true,
      physics: const NeverScrollableScrollPhysics(),
      childAspectRatio: 2.6,
      children: [
        for (final entry in values.entries)
          DecoratedBox(
            decoration: BoxDecoration(
              border: Border.all(color: Theme.of(context).dividerColor),
              borderRadius: BorderRadius.circular(8),
            ),
            child: Center(
              child: Text('${entry.key}: ${entry.value}'),
            ),
          ),
      ],
    );
  }
}
