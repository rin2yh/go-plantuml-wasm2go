import re,sys
R=sys.argv[1]+'/net/sourceforge/plantuml/'
def ed(p,*prs):
  s=open(R+p,encoding='utf-8').read()
  for a,b in prs:
    if s.count(a)!=1: sys.exit(f'{p}: {s.count(a)} matches: {a[:70]}')
    s=s.replace(a,b)
  open(R+p,'w',encoding='utf-8').write(s)
ed('core/TextBlockExporter.java',('''		if (format == FileFormat.PNG)
			return exportPngTo(os, PngCanvas::new);

		if (format == FileFormat.ATXT || format == FileFormat.UTXT)
			return exportTxtTo(os);

''',''),('''		if (format == FileFormat.PDF || format == FileFormat.PDF_DETERMINISTIC) {
			final XDimension2D dim = calculateFinalDimension();''','''		if (false) {
			final XDimension2D dim = calculateFinalDimension();'''))
ed('FileFormat.java',('''			if (this == PDF || this == PDF_DETERMINISTIC)
				return new StringBounderOpenPdf();
''',''))
ed('math/ScientificEquationSafe.java',('new ScientificEquationSafe(formula, new AsciiMath(formula))','new ScientificEquationSafe(formula, null)'),('new ScientificEquationSafe(formula, new LatexBuilder(formula))','new ScientificEquationSafe(formula, null)'),('return equation.getSource();','return formula;'))
ed('UgDiagram.java',('''			if (fileFormat == FileFormat.ATXT || fileFormat == FileFormat.UTXT)
				return exportText(os, index, fileFormat);
			return getExporter''','''			return getExporter'''))
