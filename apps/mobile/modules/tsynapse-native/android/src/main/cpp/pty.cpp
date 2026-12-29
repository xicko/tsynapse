#include <fcntl.h>
#include <jni.h>
#include <pty.h>
#include <signal.h>
#include <sys/ioctl.h>
#include <sys/wait.h>
#include <termios.h>
#include <unistd.h>

#include <cerrno>
#include <cstring>
#include <string>
#include <vector>

namespace {

constexpr int kNotStarted = 127;
constexpr int kBySignal = 128;

class Words {
 public:
  Words(JNIEnv* env, jobjectArray words) {
    const jsize count = env->GetArrayLength(words);
    text_.reserve(count);
    for (jsize index = 0; index < count; index++) {
      auto word = static_cast<jstring>(env->GetObjectArrayElement(words, index));
      const char* characters = env->GetStringUTFChars(word, nullptr);
      text_.emplace_back(characters == nullptr ? "" : characters);
      if (characters != nullptr) env->ReleaseStringUTFChars(word, characters);
      env->DeleteLocalRef(word);
    }
    for (auto& word : text_) pointers_.push_back(word.data());
    pointers_.push_back(nullptr);
  }

  char* const* data() { return pointers_.data(); }

 private:
  std::vector<std::string> text_;
  std::vector<char*> pointers_;
};

winsize SizeOf(jint columns, jint rows) {
  winsize size{};
  size.ws_col = static_cast<unsigned short>(columns);
  size.ws_row = static_cast<unsigned short>(rows);
  return size;
}

[[noreturn]] void Become(char* const* words, char* const* environment, const char* directory, long open_files) {
  sigset_t none;
  sigemptyset(&none);
  sigprocmask(SIG_SETMASK, &none, nullptr);
  for (int number = 1; number < NSIG; number++) signal(number, SIG_DFL);
  for (long file = STDERR_FILENO + 1; file < open_files; file++) close(static_cast<int>(file));
  termios line{};
  if (tcgetattr(STDIN_FILENO, &line) == 0) {
    line.c_iflag |= IUTF8;
    tcsetattr(STDIN_FILENO, TCSANOW, &line);
  }
  if (chdir(directory) == 0) execve(words[0], words, environment);
  _exit(kNotStarted);
}

void Fail(JNIEnv* env, int cause) {
  env->ThrowNew(env->FindClass("java/io/IOException"), strerror(cause));
}

}

extern "C" JNIEXPORT jintArray JNICALL Java_expo_modules_tsynapsenative_shell_Pty_start(
    JNIEnv* env, jobject, jobjectArray words, jobjectArray environment, jstring directory, jint columns, jint rows) {
  Words arguments(env, words);
  Words variables(env, environment);
  const char* path = env->GetStringUTFChars(directory, nullptr);
  if (path == nullptr) return nullptr;
  const std::string start(path);
  env->ReleaseStringUTFChars(directory, path);

  const winsize size = SizeOf(columns, rows);
  const long open_files = sysconf(_SC_OPEN_MAX);
  int master = -1;
  const pid_t process = forkpty(&master, nullptr, nullptr, &size);
  if (process == 0) Become(arguments.data(), variables.data(), start.c_str(), open_files);
  if (process < 0) {
    Fail(env, errno);
    return nullptr;
  }
  fcntl(master, F_SETFD, FD_CLOEXEC);
  fcntl(master, F_SETFL, O_NONBLOCK);
  const jint started[] = {master, process};
  jintArray answer = env->NewIntArray(2);
  if (answer != nullptr) env->SetIntArrayRegion(answer, 0, 2, started);
  return answer;
}

extern "C" JNIEXPORT void JNICALL Java_expo_modules_tsynapsenative_shell_Pty_resize(
    JNIEnv*, jobject, jint master, jint columns, jint rows) {
  const winsize size = SizeOf(columns, rows);
  ioctl(master, TIOCSWINSZ, &size);
}

extern "C" JNIEXPORT jint JNICALL Java_expo_modules_tsynapsenative_shell_Pty_waitFor(JNIEnv*, jobject, jint process) {
  int status = 0;
  while (waitpid(process, &status, 0) < 0) {
    if (errno != EINTR) return kNotStarted;
  }
  return WIFEXITED(status) ? WEXITSTATUS(status) : kBySignal + WTERMSIG(status);
}
