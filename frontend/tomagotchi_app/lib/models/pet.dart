import '../core/config/api_config.dart';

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

}
