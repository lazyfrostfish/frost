export interface Generator {
  id: string;
  label: string;
  icon: string;
  hint: string;
}

export interface GeneratorGroup {
  label: string;
  items: Generator[];
}

const plain = "创建项目文件夹，稍后可自行添加构建文件。";

export const GENERATORS: GeneratorGroup[] = [
  {
    label: "新建项目",
    items: [{ id: "empty", label: "空项目", icon: "folder", hint: "一个空文件夹，之后自行添加文件。" }],
  },
  {
    label: "Java",
    items: [
      { id: "java", label: "Java", icon: "file-java", hint: plain },
      { id: "spring-boot", label: "Spring Boot", icon: "file-maven", hint: plain },
      { id: "quarkus", label: "Quarkus", icon: "file-java", hint: plain },
      { id: "micronaut", label: "Micronaut", icon: "file-java", hint: plain },
    ],
  },
  {
    label: "Kotlin",
    items: [
      { id: "kotlin", label: "Kotlin", icon: "file-kotlin", hint: plain },
      { id: "android", label: "Android", icon: "file-kotlin", hint: plain },
      { id: "ktor", label: "Ktor", icon: "file-kotlin", hint: plain },
    ],
  },
  { label: "Scala", items: [{ id: "scala", label: "Scala", icon: "file-scala", hint: plain }] },
  {
    label: "Python",
    items: [
      { id: "python", label: "Python", icon: "file-python", hint: plain },
      { id: "django", label: "Django", icon: "file-python", hint: plain },
      { id: "fastapi", label: "FastAPI", icon: "file-python", hint: plain },
      { id: "flask", label: "Flask", icon: "file-python", hint: plain },
    ],
  },
  {
    label: "JavaScript",
    items: [
      { id: "node", label: "Node.js", icon: "file-npm", hint: plain },
      { id: "vite", label: "Vite", icon: "file-js", hint: plain },
      { id: "react", label: "React", icon: "file-jsx", hint: plain },
      { id: "next", label: "Next.js", icon: "file-js", hint: plain },
      { id: "vue", label: "Vue", icon: "file-vue", hint: plain },
    ],
  },
  {
    label: "TypeScript",
    items: [
      { id: "ts", label: "TypeScript", icon: "file-ts", hint: plain },
      { id: "react-ts", label: "React", icon: "file-tsx", hint: plain },
    ],
  },
  {
    label: "Rust",
    items: [{ id: "rust", label: "Rust", icon: "file-rust", hint: plain }],
  },
  {
    label: "Go",
    items: [{ id: "go", label: "Go", icon: "file-go", hint: plain }],
  },
  {
    label: "其他",
    items: [
      { id: "csharp", label: "C#", icon: "file-csharp", hint: plain },
      { id: "php", label: "PHP", icon: "file-php", hint: plain },
      { id: "ruby", label: "Ruby", icon: "file-ruby", hint: plain },
      { id: "dart", label: "Dart", icon: "file-dart", hint: plain },
    ],
  },
];

export function generatorById(id: string): Generator {
  for (const group of GENERATORS) {
    const found = group.items.find((item) => item.id === id);
    if (found) return found;
  }
  return GENERATORS[0].items[0];
}
