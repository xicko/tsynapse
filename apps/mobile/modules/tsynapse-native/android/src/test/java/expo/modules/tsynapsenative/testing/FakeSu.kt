package expo.modules.tsynapsenative.testing

import expo.modules.tsynapsenative.root.RootAccess
import expo.modules.tsynapsenative.root.RootChoice
import expo.modules.tsynapsenative.root.RootMemory
import expo.modules.tsynapsenative.root.RootShell
import expo.modules.tsynapsenative.storage.ServiceDatabase
import kotlinx.coroutines.CoroutineScope
import kotlinx.coroutines.Dispatchers
import java.io.File

internal class FakeSu(private val folder: File) {
  private val su = File(folder, "su")
  private val programs = File(folder, "programs")
  private val calls = File(folder, "calls")
  private val questions = File(folder, "questions")

  val searchPath: String
    get() = "/no/such/folder:${folder.path}"

  val commands: List<String>
    get() = if (calls.exists()) calls.readLines() else emptyList()

  val timesAsked: Int
    get() = if (questions.exists()) questions.readLines().size else 0

  fun file(name: String) = File(folder, name)

  fun agrees(): FakeSu = apply {
    knows("id", "echo 0")
    does(START_SHELL.replace("PROGRAMS", programs.path))
  }

  fun refuses() = does("echo 'Permission denied' >&2\nexit 13")

  fun saysNothing() = does("exec sleep 60")

  fun isGone() {
    su.delete()
  }

  fun does(script: String) = write(su, "echo asked >>'${questions.path}'\n$script")

  fun knows(program: String, script: String = "") {
    programs.mkdirs()
    write(File(programs, program), "echo \"$program $*\" >>'${calls.path}'\n$script")
  }

  fun knowsScripts(answer: String) {
    programs.mkdirs()
    write(File(programs, "sh"), "shift 3\necho \"$*\" >>'${calls.path}'\n$answer")
  }

  fun forgetCommands() {
    calls.delete()
  }

  fun shell(
    questionMillis: Long = 20_000,
    quietMillis: Long = 60_000,
    environment: Map<String, String> = System.getenv(),
  ) = RootShell(CoroutineScope(Dispatchers.Default), searchPath, environment, questionMillis, quietMillis)

  fun access(database: ServiceDatabase, questionMillis: Long = 20_000): RootAccess {
    val memory = RootMemory(database)
    memory.choice = RootChoice.AGREED
    return RootAccess(shell(questionMillis), memory)
  }

  private fun write(file: File, script: String) {
    file.writeText("#!/bin/sh\n$script\n")
    file.setExecutable(true)
  }

  private companion object {
    const val START_SHELL = "PATH='PROGRAMS':/usr/bin:/bin:/usr/sbin:/sbin\nexport PATH\nexec /bin/sh"
  }
}
