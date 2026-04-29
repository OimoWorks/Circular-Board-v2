class LoginRequest {
  final String associationCode;
  final String email;
  final String password;

  const LoginRequest({
    required this.associationCode,
    required this.email,
    required this.password,
  });

  Map<String, dynamic> toJson() => {
        'association_code': associationCode,
        'email': email,
        'password': password,
      };
}

class AuthTokens {
  final String accessToken;
  final String refreshToken;

  const AuthTokens({required this.accessToken, required this.refreshToken});

  factory AuthTokens.fromJson(Map<String, dynamic> json) => AuthTokens(
        accessToken: json['access_token'] as String,
        refreshToken: json['refresh_token'] as String,
      );
}

class UserInfo {
  final String id;
  final String associationId;
  final String email;
  final String username;
  final String role;

  const UserInfo({
    required this.id,
    required this.associationId,
    required this.email,
    required this.username,
    required this.role,
  });

  factory UserInfo.fromJson(Map<String, dynamic> json) => UserInfo(
        id: json['id'] as String,
        associationId: json['association_id'] as String,
        email: json['email'] as String,
        username: json['username'] as String,
        role: json['role'] as String,
      );

  bool get isAdmin => role == 'admin';
}

class LoginResponse {
  final AuthTokens tokens;
  final UserInfo user;

  const LoginResponse({required this.tokens, required this.user});

  factory LoginResponse.fromJson(Map<String, dynamic> json) => LoginResponse(
        tokens: AuthTokens.fromJson(json),
        user: UserInfo.fromJson(json['user'] as Map<String, dynamic>),
      );
}
