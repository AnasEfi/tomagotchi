import '../core/config/app_config.dart';

class Pet {
  final int id;
  final String name;
  final String photoUrl;
  final int hunger;
  final int happiness;
  final int energy;

  Pet({
    required this.id,
    required this.name,
    required this.photoUrl,
    required this.hunger,
    required this.happiness,
    required this.energy,
  });

  factory Pet.fromJson(Map<String, dynamic> json) {
    final rawPhoto = json['photo_url']?.toString() ?? '';
    final fullPhotoUrl = rawPhoto.isNotEmpty
        ? '${ApiConfig.baseUrl}$rawPhoto?t=${DateTime.now().millisecondsSinceEpoch}'
        : '';

    return Pet(
      id: json['id'] ?? 1,
      name: json['name'] ?? 'Питомец',
      photoUrl: fullPhotoUrl,
      hunger: json['hunger'] ?? 80,
      happiness: json['happiness'] ?? 80,
      energy: json['energy'] ?? 80,
    );
  }
}