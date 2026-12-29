package net.sourceforge.plantuml;

import static java.nio.charset.StandardCharsets.UTF_8;

import java.io.ByteArrayOutputStream;
import java.io.IOException;
import java.io.InputStream;
import java.io.OutputStream;
import java.io.PrintStream;

import net.sourceforge.plantuml.klimt.color.ColorMapper;
import net.sourceforge.plantuml.teavm.c.PSystemBuilderC;
import net.sourceforge.plantuml.teavm.c.StderrStream;
import net.sourceforge.plantuml.teavm.c.StdinStream;
import net.sourceforge.plantuml.teavm.c.StdoutStream;

/**
 * Reads PlantUML from standard input and writes the SVG of its first diagram.
 * --svg-vega, --decimal and --dark-mode serve the regression tests.
 */
public final class RenderSvg {
	public static void main(String[] args) throws IOException {
		// TeaVM's C backend writes System.err to standard output, which must only carry the SVG
		final PrintStream messages = new PrintStream(new StderrStream(), true);
		System.setErr(messages);
		System.setOut(messages);
		FileFormat format = FileFormat.SVG;
		boolean dark = false;
		int decimal = -1;
		for (int i = 0; i < args.length; i++) {
			if (args[i].equals("--svg-vega"))
				format = FileFormat.SVG_DETERMINISTIC;
			else if (args[i].equals("--dark-mode"))
				dark = true;
			else if (args[i].equals("--decimal"))
				decimal = Integer.parseInt(args[++i]);
		}
		FileFormatOption option = new FileFormatOption(format);
		if (dark)
			option = option.withColorMapper(ColorMapper.DARK_MODE);
		if (decimal >= 0)
			option = option.withDecimal(decimal);

		final String[] lines = read(new StdinStream()).split("\r\n|\r|\n", -1);
		final ByteArrayOutputStream svg = new ByteArrayOutputStream();
		PSystemBuilderC.getInstance().createDiagram(lines).exportDiagram(svg, 0, option);
		final OutputStream out = new StdoutStream();
		out.write(svg.toByteArray());
		out.flush();
	}

	private static String read(InputStream in) throws IOException {
		final ByteArrayOutputStream result = new ByteArrayOutputStream();
		final byte[] buffer = new byte[8192];
		int n;
		while ((n = in.read(buffer, 0, buffer.length)) > 0)
			result.write(buffer, 0, n);
		return new String(result.toByteArray(), UTF_8);
	}
}
