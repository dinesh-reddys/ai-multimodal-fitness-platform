import 'package:flutter/material.dart';

import '../../models/analysis_result.dart';

class WorkoutPlanView extends StatelessWidget {
  const WorkoutPlanView({required this.plan, super.key});

  final WorkoutPlan plan;

  @override
  Widget build(BuildContext context) {
    return Column(
      crossAxisAlignment: CrossAxisAlignment.start,
      children: [
        Text(plan.title, style: Theme.of(context).textTheme.titleLarge),
        const SizedBox(height: 4),
        Text('${plan.daysPerWeek} days per week'),
        const SizedBox(height: 12),
        for (final block in plan.blocks)
          Padding(
            padding: const EdgeInsets.only(bottom: 12),
            child: Column(
              crossAxisAlignment: CrossAxisAlignment.start,
              children: [
                Text(block.name, style: Theme.of(context).textTheme.titleMedium),
                for (final exercise in block.exercises)
                  ListTile(
                    contentPadding: EdgeInsets.zero,
                    leading: const Icon(Icons.fitness_center),
                    title: Text(exercise.name),
                    subtitle: Text(
                      '${exercise.sets} sets x ${exercise.reps}, ${exercise.restSeconds}s rest',
                    ),
                  ),
              ],
            ),
          ),
      ],
    );
  }
}
