import 'dart:io';
import 'package:flutter/foundation.dart'

    class ApiConfig {
  static String get baseUrl {
    if (!kIsWeb && Platform.isAndroid){
      return 'http://10.0.2.2:8080';
  }
    return 'http://localhost:8080';
    }
    }