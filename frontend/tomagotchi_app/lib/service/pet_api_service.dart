import 'dart:convert';
import 'package:http/http.dart' as http;
import 'package:tomagotchi_app/core/config/app_config.dart';
import '../core/config/api_config.dart';
import '../models/pet.dart';

class PetApiService {
  Future<Pet> fetchPet() async {
    final response = await http.get(Uri.parse('${ApiConfig.baseUrl}/pet'));
    if (response.statusCode == 200) {
      return Pet.fromJson(jsonDecode(response.body));
    }
    throw Exception('Ошибка загрузки питомца: ${response.statusCode}');
  }
  Future<Pet> performAction(String actionType) async {
    final response = await http.post(
      Uri.parse('${ApiConfig.baseUrl}/pet/action?type=$actionType'),
    );
    if (response.statusCode == 200){
      return Pet.fromJson(jsonDecode(response.body));
    }
    throw Exception('Ошибка действия: ${response.statusCode}');
  }
  Future<Pet> uploadPhoto(String filePath) async {
    final request = http.MultipartRequest(
      'POST',
      Uri.parse('${ApiConfig.baseUrl}/pet/photo'),
    );
    request.files.add(await http.MultipartFile.fromPath('photo', filePath));

    final streamedResponse = await request.send();
    final response = await http.Response.fromStream(streamedResponse)
    if (response.statusCode == 200) {
      return Pet.fromJson(jsonDecode(response.body));
    }
    throw Exception('Ошибка загрузки фото: ${response.statusCode}');
  }
}
