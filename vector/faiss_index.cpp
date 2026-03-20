#include <faiss/IndexFlat.h>
#include <faiss/index_io.h>

#include <mutex>
#include <memory>
#include <string>
#include <unordered_map>
#include <utility>
#include <vector>

// FaissIndex stores agent embeddings and supports top-k similarity search.
class FaissIndex {
 public:
  explicit FaissIndex(int dim)
      : dim_(dim), index_(new faiss::IndexFlatIP(dim)) {}

  void AddAgentEmbedding(const std::string& agent_id,
                         const std::vector<float>& embedding) {
    if (embedding.size() != static_cast<size_t>(dim_)) {
      return;
    }
    std::lock_guard<std::mutex> lock(mu_);
    index_->add(1, embedding.data());
    ids_.push_back(agent_id);
  }

  std::vector<std::string> Search(const std::vector<float>& query, int k) {
    std::vector<std::string> out;
    if (query.size() != static_cast<size_t>(dim_) || k <= 0) {
      return out;
    }
    std::lock_guard<std::mutex> lock(mu_);
    if (index_->ntotal == 0) {
      return out;
    }

    std::vector<faiss::idx_t> idx(k);
    std::vector<float> dist(k);
    index_->search(1, query.data(), k, dist.data(), idx.data());
    for (int i = 0; i < k; ++i) {
      if (idx[i] >= 0 && idx[i] < static_cast<faiss::idx_t>(ids_.size())) {
        out.push_back(ids_[idx[i]]);
      }
    }
    return out;
  }

 private:
  int dim_;
  std::unique_ptr<faiss::Index> index_;
  std::vector<std::string> ids_;
  std::mutex mu_;
};
