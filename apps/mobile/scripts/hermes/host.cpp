#include <hermes/hermes.h>
#include <jsi/jsi.h>

#include <fstream>
#include <iostream>
#include <iterator>
#include <memory>
#include <string>

using namespace facebook;

class File : public jsi::Buffer {
 public:
  explicit File(const std::string &path) {
    std::ifstream input(path, std::ios::binary);
    if (!input) throw std::runtime_error("cannot read " + path);
    bytes_.assign(std::istreambuf_iterator<char>(input), {});
  }
  size_t size() const override { return bytes_.size(); }
  const uint8_t *data() const override {
    return reinterpret_cast<const uint8_t *>(bytes_.data());
  }

 private:
  std::string bytes_;
};

int main(int count, char **names) {
  auto settings = ::hermes::vm::RuntimeConfig::Builder().withMicrotaskQueue(true).build();
  auto runtime = facebook::hermes::makeHermesRuntime(settings);
  auto print = jsi::Function::createFromHostFunction(
      *runtime, jsi::PropNameID::forAscii(*runtime, "print"), 1,
      [](jsi::Runtime &inside, const jsi::Value &, const jsi::Value *words, size_t) {
        std::cout << words[0].toString(inside).utf8(inside) << std::endl;
        return jsi::Value::undefined();
      });
  runtime->global().setProperty(*runtime, "print", print);
  try {
    for (int index = 1; index < count; index++) {
      runtime->evaluateJavaScript(std::make_shared<File>(names[index]), names[index]);
      while (!runtime->drainMicrotasks()) {
      }
    }
  } catch (const std::exception &error) {
    std::cerr << error.what() << std::endl;
    return 1;
  }
  return 0;
}
