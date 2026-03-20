#include <cstdlib>
#include <iostream>
#include <string>
#include <vector>

#include "faiss_index.cpp"
#include "httplib.h"
#include "json.hpp"

using json = nlohmann::json;

// Simple placeholder embedder. Replace with a production encoder.
std::vector<float> embed_text(const std::string& text, int dim) {
  std::vector<float> v(dim, 0.0f);
  for (size_t i = 0; i < text.size(); ++i) {
    v[i % dim] += static_cast<float>((text[i] % 31)) / 31.0f;
  }
  return v;
}

int main() {
  const int dim = 64;
  FaissIndex index(dim);

  httplib::Server server;

  server.Post("/upsert", [&](const httplib::Request& req, httplib::Response& res) {
    auto body = json::parse(req.body, nullptr, false);
    if (body.is_discarded()) {
      res.status = 400;
      res.set_content(R"({"error":"invalid json"})", "application/json");
      return;
    }
    std::string agent_id = body.value("agent_id", "");
    std::string profile = body.value("profile", "");
    if (agent_id.empty()) {
      res.status = 400;
      res.set_content(R"({"error":"agent_id required"})", "application/json");
      return;
    }

    index.AddAgentEmbedding(agent_id, embed_text(profile, dim));
    res.set_content(R"({"ok":true})", "application/json");
  });

  server.Post("/search", [&](const httplib::Request& req, httplib::Response& res) {
    auto body = json::parse(req.body, nullptr, false);
    if (body.is_discarded()) {
      res.status = 400;
      res.set_content(R"({"error":"invalid json"})", "application/json");
      return;
    }
    std::string task = body.value("task", "");
    int k = body.value("k", 5);
    auto ids = index.Search(embed_text(task, dim), k);
    json out = {{"agent_ids", ids}};
    res.set_content(out.dump(), "application/json");
  });

  std::cout << "vector service listening on 0.0.0.0:8082" << std::endl;
  server.listen("0.0.0.0", 8082);
  return 0;
}
